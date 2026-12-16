package build_test

import (
	"debug/dwarf"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

var covered = map[string]string{
	"q/q.go":      "package q\n\nfunc Q(n int) int {\n\tif n > 0 {\n\t\treturn n\n\t}\n\treturn -n\n}\n",
	"p/p.go":      "package p\n\nimport \"example.com/m/q\"\n\nfunc Add(a, b int) int {\n\tif a < 0 {\n\t\treturn q.Q(a) + b\n\t}\n\treturn a + b\n}\n",
	"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n\nfunc FuzzAdd(f *testing.F) {\n\tf.Add(1)\n\tf.Fuzz(func(t *testing.T, n int) { _ = Add(n, n) })\n}\n",
	"p/x_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestExternal(t *testing.T) { _ = p.Add(2, 3) }\n",
}

var coveredPkg = build.Package{ImportPath: "example.com/m/p", ModulePath: "example.com/m", GoVersion: "1.27", GoFiles: []string{"p.go"}, TestGoFiles: []string{"p_test.go"}, XTestGoFiles: []string{"x_test.go"}}

func goTestC(t *testing.T, dir, out string, flags ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-c", "-o", out}, flags, []string{"."})...)
	cmd.Dir = dir
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go test -c %q: %v\n%s", flags, err, msg)
	}
}

func nativeBuild(t *testing.T, environ []string, dir string, in build.Instrument) string {
	t.Helper()
	pkg := coveredPkg
	pkg.Dir = dir
	bin := filepath.Join(t.TempDir(), "native.test")
	if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: t.TempDir(), Env: environ, Instrument: in}); err != nil {
		t.Fatal(err)
	}
	return bin
}

func coverRun(t *testing.T, bin, dir string) (int, string, string) {
	t.Helper()
	gcd := t.TempDir()
	profile := filepath.Join(t.TempDir(), "c.out")
	code, out := runBinary(t, bin, dir, "-test.gocoverdir="+gcd, "-test.coverprofile="+profile)
	b, err := os.ReadFile(profile)
	if err != nil {
		t.Fatal(err)
	}
	head, body, _ := strings.Cut(string(b), "\n")
	lines := strings.Split(strings.TrimSpace(body), "\n")
	slices.Sort(lines)
	return code, durations.ReplaceAllString(out, "D"), head + "\n" + strings.Join(lines, "\n")
}

func TestACoverageBinaryReportsWhatGoTestsCoverageBinaryReports(t *testing.T) {
	cases := []struct {
		name  string
		flags []string
		cover build.Cover
	}{
		{"set", []string{"-cover"}, build.Cover{Mode: "set"}},
		{"count", []string{"-covermode=count"}, build.Cover{Mode: "count"}},
		{"atomic", []string{"-covermode=atomic"}, build.Cover{Mode: "atomic"}},
		{"coverpkg", []string{"-coverpkg=./...,example.com/m/q"}, build.Cover{Mode: "set", Patterns: []string{"./...", "example.com/m/q"}, Selected: []string{"example.com/m/q", "example.com/m/p"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			environ := env(t)
			dir := filepath.Join(setup(t, fixture{goVersion: "1.27", files: covered}), "p")
			ref := filepath.Join(t.TempDir(), "ref.test")
			goTestC(t, dir, ref, c.flags...)
			cover := c.cover
			bin := nativeBuild(t, environ, dir, build.Instrument{Cover: &cover})
			wantCode, want, wantProfile := coverRun(t, ref, dir)
			gotCode, got, gotProfile := coverRun(t, bin, dir)
			if wantCode != gotCode || want != got || wantProfile != gotProfile {
				t.Fatalf("exit go test -c %d, native %d\ngo test -c:\n%s\n%s\nnative:\n%s\n%s", wantCode, gotCode, want, wantProfile, got, gotProfile)
			}
		})
	}
}

func TestAFuzzBinaryFuzzesLikeGoTestsFuzzBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("instruments the dependencies for fuzzing")
	}
	environ := env(t)
	dir := filepath.Join(setup(t, fixture{goVersion: "1.27", files: covered}), "p")
	ref := filepath.Join(t.TempDir(), "ref.test")
	goTestC(t, dir, ref, "-fuzz=FuzzAdd")
	bin := nativeBuild(t, environ, dir, build.Instrument{Fuzz: true})
	args := []string{"-test.run=^$", "-test.fuzz=FuzzAdd", "-test.fuzztime=20x", "-test.parallel=1"}
	wantCode, want := runBinary(t, ref, dir, append(args, "-test.fuzzcachedir="+t.TempDir())...)
	gotCode, got := runBinary(t, bin, dir, append(args, "-test.fuzzcachedir="+t.TempDir())...)
	const unguided = "not built with coverage instrumentation"
	if wantCode != gotCode || strings.Contains(want, "PASS") != strings.Contains(got, "PASS") || strings.Contains(want, unguided) || strings.Contains(got, unguided) {
		t.Fatalf("exit go test -c %d, native %d\ngo test -c:\n%s\nnative:\n%s", wantCode, gotCode, want, got)
	}
}

func TestKeepDebugLeavesTheSymbolsAProfileNeeds(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("reads ELF sections")
	}
	environ := env(t)
	dir := filepath.Join(setup(t, fixture{goVersion: "1.27", files: covered}), "p")
	for _, keep := range []bool{false, true} {
		bin := nativeBuild(t, environ, dir, build.Instrument{KeepDebug: keep})
		f, err := elf.Open(bin)
		if err != nil {
			t.Fatal(err)
		}
		hasDebug := f.Section(".debug_info") != nil && f.Section(".symtab") != nil
		f.Close()
		if hasDebug != keep {
			t.Errorf("keep debug %v: debug sections %v", keep, hasDebug)
		}
	}
}

func TestAScheduledBuildKeepsTheDebugInformationOfADependencyOnlyWhenItIsAskedFor(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("reads ELF sections")
	}
	env(t)
	f := fixture{goVersion: "1.27", files: map[string]string{
		"d/d.go":      "package d\n\n//go:noinline\nfunc Twice(n int) int { return n * 2 }\n",
		"p/p.go":      "package p\n\nimport \"example.com/m/d\"\n\nvar Four = d.Twice(2)\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestFour(t *testing.T) {\n\tif Four != 4 {\n\t\tt.Fatal(Four)\n\t}\n}\n",
	}, goFiles: []string{"p.go"}, testGoFiles: []string{"p_test.go"}}
	dir, objs := setup(t, f), build.NewObjects(t.TempDir(), time.Now)
	for _, keep := range []bool{false, true, false} {
		bin, err := scheduledBuild(t, f, dir, objs, build.Instrument{KeepDebug: keep})
		if err != nil {
			t.Fatal(err)
		}
		e, err := elf.Open(bin)
		if err != nil {
			t.Fatal(err)
		}
		units := map[string]bool{}
		if d, err := e.DWARF(); err == nil {
			for r := d.Reader(); ; {
				entry, err := r.Next()
				if err != nil || entry == nil {
					break
				}
				if entry.Tag == dwarf.TagCompileUnit {
					name, _ := entry.Val(dwarf.AttrName).(string)
					units[name] = true
				}
				r.SkipChildren()
			}
		}
		e.Close()
		if units["example.com/m/d"] != keep || units["example.com/m/p"] != keep {
			t.Errorf("keep debug %v: debug information of the dependency %v, of the package under test %v", keep, units["example.com/m/d"], units["example.com/m/p"])
		}
	}
}
