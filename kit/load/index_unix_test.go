//go:build unix

package load_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestTheIndexSeesAFileReplacedByOneOfItsSizeAndTime(t *testing.T) {
	cfg := config(t, tree{"go.mod": "module example.com/m\n\ngo 1.22\n", "a.go": "package m\n\nimport _ \"io\"\n"}, nil)
	cfg.Tests, cfg.CacheDir = false, t.TempDir()
	imports := func() string {
		res, err := load.Load(cfg, ".")
		if err != nil {
			t.Fatal(err)
		}
		return byPath(res)["example.com/m"].Imports[0]
	}
	backdate(t, cfg.Dir)
	path := filepath.Join(cfg.Dir, "a.go")
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := imports(); got != "io" {
		t.Fatalf("imports %q, want io", got)
	}
	time.Sleep(20 * time.Millisecond)
	write(t, cfg.Dir, tree{"a.go": "package m\n\nimport _ \"os\"\n"})
	if err := os.Chtimes(path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := imports(); got != "os" {
		t.Errorf("imports %q after the file was replaced by one of its size and time, want os", got)
	}
}
