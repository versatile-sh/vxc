package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	return pk != nil && pk.Phases[trace.Link] != nil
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
		code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-cache", t.TempDir(), "-trace", tf, "./a", "./r", "--"}, flags)...)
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

func TestAnUnknownBuildModeIsAUsageError(t *testing.T) {
	dir := repo(t)
	if code, _, errOut := run(t, dir, "-build", "bazel", "-dry-run"); code != 2 || !strings.Contains(errOut, `unknown -build "bazel": go or native`) {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestANativeBuildWithTagsLinksTheTaggedFilesLikeGoTest(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"g/on.go":     "//go:build feat\n\npackage g\n\nfunc F() int { return 1 }\n",
		"g/off.go":    "//go:build !feat\n\npackage g\n\nfunc F() int { return 0 }\n",
		"g/g_test.go": "package g\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(F())\n\t}\n}\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "tags")
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-tags", "feat", "./g")
	cmd.Dir = dir
	want, err := cmd.Output()
	if err != nil {
		t.Fatalf("go test: %v\n%s", err, want)
	}
	code, got, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./g", "--", "-count=1", "-tags", "feat")
	if w, g := goTestTimes.ReplaceAllString(string(want), "T"), goTestTimes.ReplaceAllString(got, "T"); code != 0 || w != g {
		t.Fatalf("code %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", code, w, g, errOut)
	}
}

var stackNoise = regexp.MustCompile(`0x[0-9a-f]+\??|goroutine \d+`)

func TestANativePanicPrintsTheStackPathsGoTestDoes(t *testing.T) {
	for _, flags := range [][]string{{"-count=1"}, {"-count=1", "-trimpath"}} {
		dir := repo(t)
		write(t, dir, map[string]string{"p/p.go": "package p\n\nfunc Boom() { panic(\"boom\") }\n", "p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestBoom(t *testing.T) { Boom() }\n"})
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-q", "-m", "panic")
		t.Setenv("GOROOT", "")
		cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test"}, flags, []string{"./p"})...)
		cmd.Dir = dir
		want, _ := cmd.Output()
		code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-cache", t.TempDir(), "./p", "--"}, flags)...)
		clean := func(s string) string { return stackNoise.ReplaceAllString(goTestTimes.ReplaceAllString(s, "T"), "N") }
		if code != 1 || clean(string(want)) != clean(got) || !strings.Contains(got, "runtime/panic.go") || strings.Contains(got, "$GOROOT") {
			t.Fatalf("%v: code %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", flags, code, want, got, errOut)
		}
	}
}
