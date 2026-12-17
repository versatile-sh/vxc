package app_test

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func mergedBlocks(t *testing.T, path string) map[string]bool {
	t.Helper()
	_, blocks := profileParts(t, path)
	out := map[string]bool{}
	for _, l := range blocks {
		i := strings.LastIndex(l, " ")
		out[l[:i]] = out[l[:i]] || l[i+1:] != "0"
	}
	return out
}

func TestCoverpkgCoversDependenciesOutsideThePatternWalkLikeGoTest(t *testing.T) {
	files := cloneFiles(coverModule)
	files["testdata/e/e.go"] = "package e\n\nfunc E(n int) int {\n\tif n > 0 {\n\t\treturn n\n\t}\n\treturn -n\n}\n"
	files["b/b_test.go"] = "package b\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/testdata/e\"\n)\n\nfunc TestB(t *testing.T) {\n\tif B() != 2 || e.E(1) != 1 {\n\t\tt.Fatal(\"B\")\n\t}\n}\n"
	for _, mode := range []string{"go", "native", "scheduled"} {
		for _, pkgs := range [][]string{{"./..."}, {"./a", "./b", "./d"}} {
			t.Run(mode+" "+strings.Join(pkgs, " "), func(t *testing.T) {
				dir := coverRepo(t, files)
				want, got := filepath.Join(t.TempDir(), "go.out"), filepath.Join(t.TempDir(), "vxtest.out")
				oracle := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1", "-covermode=set", "-coverpkg=./...", "-coverprofile=" + want}, pkgs)...)
				oracle.Dir = dir
				if out, err := oracle.CombinedOutput(); err != nil {
					t.Fatalf("go test: %v\n%s", err, out)
				}
				code, _, errOut := run(t, dir, slices.Concat([]string{"-all", "-build", mode, "-cache", t.TempDir()}, pkgs, []string{"--", "-count=1", "-covermode=set", "-coverpkg=./...", "-coverprofile=" + got})...)
				if code != 0 {
					t.Fatalf("code %d: %q", code, errOut)
				}
				w, g := mergedBlocks(t, want), mergedBlocks(t, got)
				if len(w) == 0 || len(w) != len(g) {
					t.Fatalf("blocks\ngo test: %v\nvxtest:  %v", w, g)
				}
				for k, v := range w {
					if g[k] != v {
						t.Fatalf("block %s: go test %v, vxtest %v", k, v, g[k])
					}
				}
			})
		}
	}
}
