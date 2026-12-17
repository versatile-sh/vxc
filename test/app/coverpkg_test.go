package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func coverText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCoverpkgCountsEveryPackageAfterAnEditOfOneTestFile(t *testing.T) {
	for _, build := range []string{"go", "scheduled"} {
		t.Run(build, func(t *testing.T) {
			dir, cache := coverRepo(t, coverModule), t.TempDir()
			for _, step := range []string{"first run", "a_test.go edited", "same again"} {
				if step == "a_test.go edited" {
					write(t, dir, map[string]string{"a/a_test.go": strings.Replace(coverModule["a/a_test.go"], `"A"`, `"not A"`, 1)})
				}
				got, want := filepath.Join(t.TempDir(), "vxtest.out"), filepath.Join(t.TempDir(), "go.out")
				code, out, errOut := run(t, dir, "-all", "-build", build, "-cache", cache, "./...", "--", "-p=1", "-coverpkg=./...", "-coverprofile="+got)
				oracle := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-p=1", "-coverpkg=./...", "-coverprofile="+want, "./...")
				oracle.Dir = dir
				text, err := oracle.Output()
				if err != nil {
					t.Fatalf("go test: %v\n%s", err, text)
				}
				if code != 0 || !slices.Equal(coverLines(out), coverLines(string(text))) || coverText(t, got) != coverText(t, want) {
					t.Errorf("%s: code %d\n%q\ngo test\n%q\nprofile\n%s\ngo test\n%s\nerr %s", step, code, coverLines(out), coverLines(string(text)), coverText(t, got), coverText(t, want), errOut)
				}
			}
		})
	}
}
