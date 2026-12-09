package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/trace"
)

func linkedByGo(t *testing.T, traceFile, pkg string) bool {
	t.Helper()
	b, err := os.ReadFile(traceFile)
	if err != nil {
		t.Fatal(err)
	}
	var tr trace.Trace
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatal(err)
	}
	pk := tr.Packages[pkg]
	if pk == nil || pk.Phases[trace.Link] == nil {
		return false
	}
	return pk.Phases[trace.Link].Actions > pk.Phases[trace.Link].Cached
}

func TestANativeBuildRunsLikeGoTestWithoutGoTestC(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"r/r.go": "package r\n", "r/r_test.go": reportOrderTests})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "native")
	for _, flags := range [][]string{{"-count=1"}, {"-count=1", "-json"}} {
		cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test"}, flags, []string{"./a", "./r"})...)
		cmd.Dir = dir
		want, _ := cmd.Output()
		tf := filepath.Join(t.TempDir(), "trace.json")
		code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-trace", tf, "./a", "./r", "--"}, flags)...)
		w, g := goTestTimes.ReplaceAllString(string(want), "T"), goTestTimes.ReplaceAllString(got, "T")
		if slices.Contains(flags, "-json") {
			w, g = strings.Join(normalizeJSON(string(want)), "\n"), strings.Join(normalizeJSON(got), "\n")
		}
		if code != 1 || w != g {
			t.Fatalf("%v: code %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", flags, code, w, g, errOut)
		}
		if linkedByGo(t, tf, "example.com/m/r") {
			t.Fatalf("%v: example.com/m/r was linked by go test -c", flags)
		}
	}
}

var taggedModule = map[string]string{
	"d/d_extra.go": "//go:build extra\n\npackage d\n\nconst D = 1\n",
	"d/d_plain.go": "//go:build !extra\n\npackage d\n\nconst D = 2\n",
	"r/r.go":       "package r\n",
	"r/r_test.go":  "//go:build extra\n\npackage r\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/d\"\n)\n\nfunc TestTagged(t *testing.T) {\n\tif d.D != 1 {\n\t\tt.Fatal(\"dependency built without the tags\")\n\t}\n}\n",
}

func TestATaggedBuildIsNativeAndTagsItsDependencies(t *testing.T) {
	for name, c := range map[string]struct{ goflags, flag string }{"flag": {"", "-tags=extra"}, "goflags": {"-tags=extra", ""}} {
		t.Run(name, func(t *testing.T) {
			dir := repo(t)
			write(t, dir, taggedModule)
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "tagged")
			t.Setenv("GOFLAGS", c.goflags)
			goArgs, vxArgs := []string{"-count=1", "./d", "./r"}, []string{"-all", "-build", "native", "./d", "./r", "--", "-count=1"}
			if c.flag != "" {
				goArgs, vxArgs = append(goArgs, c.flag), append(vxArgs, c.flag)
			}
			goCode, want, _ := goTestFull(t, dir, goArgs...)
			calls := goSpy(t)
			code, got, errOut := run(t, dir, vxArgs...)
			if runs, compiles := goTestCalls(t, calls); len(runs)+len(compiles) > 0 {
				t.Fatalf("vxtest spawned go test on the native path: %q %q", runs, compiles)
			}
			if w, g := goTestTimes.ReplaceAllString(want, "T"), goTestTimes.ReplaceAllString(got, "T"); code != goCode || w != g {
				t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", goCode, code, w, g, errOut)
			}
		})
	}
}

func TestABuildFlagTheNativeBuildCannotApplyStaysWithGoTestC(t *testing.T) {
	dir := repo(t)
	t.Setenv("GOFLAGS", "-gcflags=work=-N")
	tf := filepath.Join(t.TempDir(), "trace.json")
	if code, out, errOut := run(t, dir, "-all", "-build", "native", "-trace", tf, "./a", "--", "-count=1"); code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	if !linkedByGo(t, tf, "example.com/m/a") {
		t.Fatal("GOFLAGS=-gcflags=work=... took the native path, which does not apply a work pattern")
	}
}

func TestAnUnknownBuildModeIsAUsageError(t *testing.T) {
	dir := repo(t)
	if code, _, errOut := run(t, dir, "-build", "bazel", "-dry-run"); code != 2 || !strings.Contains(errOut, `unknown -build "bazel": go, native or scheduled`) {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestTheNativeBuildHandsTheRemoteCacheToEveryGoCommand(t *testing.T) {
	dir := repo(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	spy := t.TempDir()
	calls := filepath.Join(spy, "calls")
	script := "#!/bin/sh\nprintf '%s %s\\n' \"$1\" \"$GOCACHEPROG\" >> '" + calls + "'\nunset GOCACHEPROG\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(spy, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", spy+string(os.PathListSeparator)+os.Getenv("PATH"))
	if code, out, errOut := run(t, dir, "-all", "-remote", "http://127.0.0.1:1/x", "./a", "--", "-count=1"); code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	b, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	var lists int
	for line := range strings.Lines(string(b)) {
		if cmd, prog, _ := strings.Cut(strings.TrimSpace(line), " "); cmd == "list" {
			if !strings.Contains(prog, "cacheprog -dir ") {
				t.Fatalf("go %s ran without the remote cache: %q", cmd, line)
			}
			lists++
		}
	}
	if lists == 0 {
		t.Fatalf("the spy saw no go list: %q", b)
	}
}
