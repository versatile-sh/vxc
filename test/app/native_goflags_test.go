package app_test

import (
	"bytes"
	"maps"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"testing"
	"time"
)

var goflagsModule = map[string]string{
	"f/f.go":           "package f\n\nimport \"runtime\"\n\nvar Version = \"dev\"\n\ntype pt struct{ x int }\n\nfunc newPt() *pt { return &pt{1} }\n\nfunc Where() string {\n\t_, file, _, _ := runtime.Caller(0)\n\treturn file\n}\n",
	"f/val.go":         "//go:build !amd64\n\npackage f\n\nfunc asmVal() int { return 1 }\n",
	"f/val_decl.go":    "//go:build amd64\n\npackage f\n\nfunc asmVal() int\n",
	"f/val_amd64.s":    "#include \"textflag.h\"\n\nTEXT ·asmVal(SB),NOSPLIT,$0-8\n#ifdef BIG\n\tMOVQ $2, ret+0(FP)\n#else\n\tMOVQ $1, ret+0(FP)\n#endif\n\tRET\n",
	"f/f_test.go":      "package f\n\nimport (\n\t\"runtime\"\n\t\"testing\"\n)\n\nvar sink int\n\nfunc TestAllocs(t *testing.T) {\n\tt.Errorf(\"allocs %v\", testing.AllocsPerRun(100, func() { sink = newPt().x }))\n}\n\nfunc TestInfo(t *testing.T) {\n\tt.Errorf(\"version %s file %s goroot %q asm %d\", Version, Where(), runtime.GOROOT(), asmVal())\n}\n",
	"f/x_test.go":      "package f_test\n\nimport (\n\t\"runtime\"\n\t\"testing\"\n)\n\nfunc TestExternal(t *testing.T) {\n\t_, file, _, _ := runtime.Caller(0)\n\tt.Errorf(\"external %s\", file)\n}\n",
	"cmd/main.go":      "package main\n\nfunc two() int { return 2 }\n\nfunc main() { println(two()) }\n",
	"cmd/main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tt.Errorf(\"two %d\", two())\n}\n",
}

func cpuProfile(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := pprof.StartCPUProfile(&b); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(50 * time.Millisecond); time.Now().Before(end); {
		_ = strings.Repeat("x", 64)
	}
	pprof.StopCPUProfile()
	return b.String()
}

func TestPerPackageBuildFlagsAreNativeAndRunAsGoTestRunsThem(t *testing.T) {
	files := maps.Clone(goflagsModule)
	files["cmd/default.pgo"] = cpuProfile(t)
	files["prof.pgo"] = files["cmd/default.pgo"]
	dir := committed(t, files)
	rows := []struct {
		goflags string
		flags   []string
	}{
		{flags: []string{"-count=1"}},
		{flags: []string{"-count=1", "-gcflags=-l"}},
		{flags: []string{"-count=1", "-gcflags=example.com/m/f=-l"}},
		{flags: []string{"-count=1", "-gcflags=all=-l", "-gcflags=example.com/m/f="}},
		{flags: []string{"-count=1", "-gcflags=./f=-l"}},
		{flags: []string{"-count=1", "-gcflags=example.com/m/cmd=-l"}},
		{flags: []string{"-count=1", "-ldflags=-X example.com/m/f.Version=set"}},
		{flags: []string{"-count=1", "-ldflags=example.com/m/f=-X example.com/m/f.Version=scoped"}},
		{flags: []string{"-count=1", "-trimpath"}},
		{flags: []string{"-count=1", "-json", "-trimpath"}},
		{flags: []string{"-count=1", "-asmflags=-D=BIG"}},
		{flags: []string{"-count=1", "-pgo=off"}},
		{flags: []string{"-count=1", "-pgo=prof.pgo"}},
		{goflags: "-gcflags=all=-l", flags: []string{"-count=1"}},
		{goflags: "-gcflags=all=-l", flags: []string{"-count=1", "-gcflags=example.com/m/f="}},
		{goflags: "-trimpath -ldflags=-X=example.com/m/f.Version=env", flags: []string{"-count=1"}},
		{goflags: "-trimpath", flags: []string{"-count=1", "-trimpath=false"}},
		{goflags: "-trimpath=1", flags: []string{"-count=1"}},
		{flags: []string{"-count=1", "-trimpath=t"}},
	}
	for _, r := range rows {
		t.Run(r.goflags+" "+strings.Join(r.flags, " "), func(t *testing.T) {
			if r.goflags != "" {
				t.Setenv("GOFLAGS", r.goflags)
			}
			pkgs := []string{"./f", "./cmd"}
			goCode, want, _ := goTestFull(t, dir, slices.Concat(r.flags, pkgs)...)
			calls := goSpy(t)
			tf := filepath.Join(t.TempDir(), "trace.json")
			code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-trace", tf}, pkgs, []string{"--"}, r.flags)...)
			if runs, compiles := goTestCalls(t, calls); len(runs)+len(compiles) > 0 {
				t.Fatalf("vxtest spawned go test on the native path: %q %q", runs, compiles)
			}
			w, g := goTestTimes.ReplaceAllString(want, "T"), goTestTimes.ReplaceAllString(got, "T")
			if slices.Contains(r.flags, "-json") {
				w, g = strings.Join(normalizeJSON(want), "\n"), strings.Join(normalizeJSON(got), "\n")
			}
			if code != goCode || w != g {
				t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", goCode, code, w, g, errOut)
			}
			for _, p := range []string{"example.com/m/f", "example.com/m/cmd"} {
				if linkedByGo(t, tf, p) {
					t.Fatalf("%s was linked by go test -c", p)
				}
			}
			if runtime.GOARCH == "amd64" && slices.Contains(r.flags, "-asmflags=-D=BIG") && !strings.Contains(g, "asm 2") {
				t.Fatalf("-asmflags did not reach the assembler:\n%s", g)
			}
		})
	}
}
