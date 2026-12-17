package app_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPackagesWhoseNamesDifferOnlyInCaseEndLikeGoTest(t *testing.T) {
	probe := t.TempDir()
	write(t, probe, map[string]string{"x": ""})
	if _, err := os.Stat(filepath.Join(probe, "X")); err == nil {
		t.Skip("the file system does not tell x from X")
	}
	const passes = "import \"testing\"\n\nfunc TestOK(t *testing.T) {}\n"
	for name, files := range map[string]map[string]string{
		"both have tests":       {"x/x_test.go": "package x\n\n" + passes, "X/x_test.go": "package x\n\n" + passes},
		"a test imports one":    {"a/a_test.go": "package a\n\nimport _ \"example.com/m/x\"\n\n" + passes},
		"a package imports one": {"a/a.go": "package a\n\nimport _ \"example.com/m/x\"\n", "a/a_test.go": "package a\n\n" + passes},
	} {
		for _, build := range []string{"go", "scheduled"} {
			t.Run(name+"/"+build, func(t *testing.T) {
				all := map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "x/x.go": "package x\n", "X/x.go": "package x\n"}
				for k, v := range files {
					all[k] = v
				}
				dir := coverRepo(t, all)
				wantCode, want := goTest(t, dir, "./...")
				if wantCode == 0 || !strings.Contains(want, "case-insensitive import collision") {
					t.Fatalf("go test: %d %s", wantCode, want)
				}
				for range 2 {
					code, out, errOut := run(t, dir, "-all", "-no-tui", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./...")
					if got := verdictLines(t, out+errOut, false); code != wantCode || !slices.Equal(got, verdictLines(t, want, false)) {
						t.Errorf("code %d, go test %d\n%s\ngo test\n%s", code, wantCode, strings.Join(got, "\n"), want)
					}
				}
			})
		}
	}
}
