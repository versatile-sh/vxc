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

func TestCorpusMatchesGoParser(t *testing.T) {
	roots := map[string]string{"std": filepath.Join(build.Default.GOROOT, "src")}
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
			counts := map[Class]int{}
			shown := 0
			err := filepath.WalkDir(roots[name], func(path string, e os.DirEntry, err error) error {
				if err != nil || e.IsDir() || !strings.HasSuffix(path, ".go") {
					return err
				}
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				class, diff := d.Compare(path, src)
				counts[class]++
				if !class.Explained() {
					if shown < 30 {
						t.Errorf("%s: %s: %s", path, class, diff)
					}
					shown++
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
