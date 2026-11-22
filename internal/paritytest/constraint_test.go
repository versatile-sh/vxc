//go:build parity

package paritytest

import (
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/source"
)

func TestLoadDecisionEqualsBuildMatchFile(t *testing.T) {
	dirs := os.Getenv("GV_CONSTRAINT_DIRS")
	if dirs == "" {
		dirs = os.Getenv("GV_PARITY_DIR")
	}
	if dirs == "" {
		t.Fatal("set GV_CONSTRAINT_DIRS to a list of Go source trees separated by the path list separator, or GV_PARITY_DIR to one; the parity tag runs only against real corpora")
	}
	for _, dir := range filepath.SplitList(dirs) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			var files, included int
			err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
					return err
				}
				files++
				want, wantErr := build.Default.MatchFile(filepath.Dir(p), d.Name())
				_, got, gotErr := source.Load(p)
				if got != want || (gotErr != nil) != (wantErr != nil) {
					t.Errorf("%s: Load = %v,%v; MatchFile = %v,%v", p, got, gotErr, want, wantErr)
				}
				if want {
					included++
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if files == 0 {
				t.Fatalf("no .go files under %s", dir)
			}
			t.Logf("%s: %d files, %d included, every decision identical", dir, files, included)
		})
	}
}
