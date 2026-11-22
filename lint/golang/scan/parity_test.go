//go:build parity

package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var corpora = []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"}

func TestCorpusMatchesGoScanner(t *testing.T) {
	root := os.Getenv("VX_SCAN_CORPUS")
	if root == "" {
		t.Fatal("set VX_SCAN_CORPUS to a directory holding the cobra, etcd, prometheus, hugo and kubernetes checkouts")
	}
	for _, name := range corpora {
		t.Run(name, func(t *testing.T) {
			var s Scanner
			files, tokens, bad := 0, 0, 0
			err := filepath.WalkDir(filepath.Join(root, name), func(path string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
					return err
				}
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				c := compare(&s, src)
				files++
				tokens += c.tokens
				if c.diff != "" {
					bad++
					t.Errorf("%s: %s", path, c.diff)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if files == 0 {
				t.Fatalf("no .go files in %s", name)
			}
			t.Logf("%s: files=%d tokens=%d mismatching=%d identical=%t", name, files, tokens, bad, bad == 0)
		})
	}
}
