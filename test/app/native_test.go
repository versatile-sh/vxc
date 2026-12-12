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

var raceLines = regexp.MustCompile(`(?m)^(--- FAIL.*|FAIL.*|ok .*|WARNING: DATA RACE|\s+testing\.go:\d+: race detected.*)$`)

func nativeMatchesGoTest(t *testing.T, dir string, goflags string, pkgs []string, flags []string, filter func(string) string) (code int, traceFile string) {
	t.Helper()
	t.Setenv("GOFLAGS", goflags)
	cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1"}, flags, pkgs)...)
	cmd.Dir = dir
	want, _ := cmd.Output()
	tf := filepath.Join(t.TempDir(), "trace.json")
	code, got, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "-cache", t.TempDir(), "-trace", tf}, pkgs, []string{"--", "-count=1"}, flags)...)
	if w, g := filter(string(want)), filter(got); w != g {
		t.Fatalf("code %d\ngo test:\n%s\nvxtest:\n%s\nstderr %q", code, w, g, errOut)
	}
	return code, tf
}

func timesOnly(s string) string { return goTestTimes.ReplaceAllString(s, "T") }

func raceOnly(s string) string {
	found := raceLines.FindAllString(s, -1)
	for i, l := range found {
		found[i] = strings.TrimSuffix(timesOnly(l+"\n"), "\n")
	}
	return strings.Join(found, "\n")
}

func raceRepo(t *testing.T) string {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "go", "env", "CGO_ENABLED").Output(); err != nil || string(out) != "1\n" {
		if os.Getenv("VXC_SKIP_CGO") != "" {
			t.Skip("cgo is disabled")
		}
		t.Fatalf("cgo is disabled, set VXC_SKIP_CGO to skip: %v", err)
	}
	dir := repo(t)
	write(t, dir, map[string]string{
		"rc/rc.go":      "package rc\n",
		"rc/rc_test.go": "package rc\n\nimport \"testing\"\n\nfunc TestRace(t *testing.T) {\n\tvar n int\n\tdone := make(chan bool)\n\tgo func() {\n\t\tn++\n\t\tdone <- true\n\t}()\n\tn++\n\t<-done\n}\n",
		"ok/ok.go":      "package ok\n",
		"ok/ok_test.go": "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "race")
	return dir
}

func TestANativeBuildWithRaceReportsADataRaceLikeGoTest(t *testing.T) {
	dir := raceRepo(t)
	for _, c := range []struct{ goflags, flags string }{{"", "-race"}, {"-race", ""}} {
		var flags []string
		if c.flags != "" {
			flags = []string{c.flags}
		}
		code, tf := nativeMatchesGoTest(t, dir, c.goflags, []string{"./ok", "./rc"}, flags, raceOnly)
		if code != 1 {
			t.Fatalf("%q %q: code %d, want 1", c.goflags, c.flags, code)
		}
		if linkedByGo(t, tf, "example.com/m/rc") {
			t.Fatalf("%q %q: example.com/m/rc was linked by go test -c", c.goflags, c.flags)
		}
	}
}

func TestANativeBuildWithGoflagsTagsLinksTheTaggedFilesLikeGoTest(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"g/on.go":     "//go:build feat\n\npackage g\n\nfunc F() int { return 1 }\n",
		"g/off.go":    "//go:build !feat\n\npackage g\n\nfunc F() int { return 0 }\n",
		"g/g_test.go": "package g\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(F())\n\t}\n}\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "tags")
	code, tf := nativeMatchesGoTest(t, dir, "-tags=feat", []string{"./g"}, nil, timesOnly)
	if code != 0 || linkedByGo(t, tf, "example.com/m/g") {
		t.Fatalf("code %d, linked by go %v", code, linkedByGo(t, tf, "example.com/m/g"))
	}
}

func TestANativeBuildWithAnUnsupportedGoflagFallsBackToGoTest(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"r/r.go": "package r\n", "r/r_test.go": reportOrderTests})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "native")
	code, tf := nativeMatchesGoTest(t, dir, "-compiler=gc", []string{"./r"}, nil, timesOnly)
	if code != 1 || !linkedByGo(t, tf, "example.com/m/r") {
		t.Fatalf("code %d, want 1 and go test -c linking example.com/m/r", code)
	}
}
