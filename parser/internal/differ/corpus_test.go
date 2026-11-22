//go:build parity

package differ

import (
	"go/build"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var matrix = []string{"go1.13", "go1.18", "go1.21", "go1.22", "go1.27"}

func matrixLen() int {
	if os.Getenv("VX_PARSER_NO_MATRIX") != "" {
		return 0
	}
	return len(matrix)
}

func TestCorpusMatchesGoParser(t *testing.T) {
	roots := map[string]string{"std": filepath.Join(build.Default.GOROOT, "src"), "goroot-test": filepath.Join(build.Default.GOROOT, "test")}
	if dir := os.Getenv("VX_PARSER_MODCACHE"); dir != "" {
		roots["modcache"] = dir
	}
	if dir := os.Getenv("VX_PARSER_CORPUS"); dir != "" {
		for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
			roots[name] = filepath.Join(dir, name)
		}
	}
	names := make([]string, 0, len(roots))
	for n := range roots {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			var d Differ
			counts := map[string]int{}
			shown := 0
			err := filepath.WalkDir(roots[name], func(path string, e os.DirEntry, err error) error {
				if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") {
					return err
				}
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				for _, v := range matrix[:matrixLen()] {
					class, diff := d.CompareVersions(path, src, v)
					counts[v+": "+string(class)]++
					if !class.Explained() {
						if shown < 30 {
							t.Errorf("%s: %s: %s: %s", path, v, class, diff)
						}
						shown++
					}
				}
				for mode, compare := range map[string]func(string, []byte) (Class, string){"all": d.Compare, "lazy": d.CompareLazy, "on-demand": d.CompareOnDemand, "resolve": d.CompareResolution} {
					class, diff := compare(path, src)
					counts[mode+": "+string(class)]++
					if !class.Explained() {
						if shown < 30 {
							t.Errorf("%s: %s: %s: %s", path, mode, class, diff)
						}
						shown++
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %v", name, counts)
		})
	}
}
