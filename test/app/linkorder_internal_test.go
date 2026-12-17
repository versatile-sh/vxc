package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

func TestClosureSizesCountTheTransitiveImports(t *testing.T) {
	leaf := &load.Package{ImportPath: "m/leaf"}
	mid := &load.Package{ImportPath: "m/mid", Imported: []*load.Package{leaf}}
	top := &load.Package{ImportPath: "m/top", Imported: []*load.Package{mid, leaf}}
	got := closureSizes([]*load.Package{leaf, mid, top})
	if got[leaf] != 1 || got[mid] != 2 || got[top] != 3 {
		t.Fatalf("sizes leaf %d mid %d top %d, want 1 2 3", got[leaf], got[mid], got[top])
	}
}

func TestAScheduledRunBuildsTheSlowestKnownTestsFirstAndUnknownOnesByTheirTestFiles(t *testing.T) {
	dir := t.TempDir()
	book := cost.Open(t.TempDir(), dir)
	var link []*load.Package
	for _, p := range []struct {
		name           string
		bytes, seconds int
	}{{"quick", 900, 1}, {"small", 10, 0}, {"slow", 5, 60}, {"large", 400, 0}, {"middle", 100, 0}} {
		file := p.name + "_test.go"
		if err := os.WriteFile(filepath.Join(dir, file), make([]byte, p.bytes), 0o600); err != nil {
			t.Fatal(err)
		}
		if p.seconds > 0 {
			book.Record(p.name, cost.Entry{Seconds: float64(p.seconds)})
		}
		link = append(link, &load.Package{ImportPath: p.name, Dir: dir, TestGoFiles: []string{file}})
	}
	var said strings.Builder
	sortLinks(link, book, 2, true, &said)
	if got := strings.Join(importPaths(link), " "); got != "large middle small slow quick" {
		t.Errorf("order %s", got)
	}
	if want := "vxtest: 3 packages have no recorded time, those with the largest test files are built first\n"; said.String() != want {
		t.Errorf("said %q, want %q", said.String(), want)
	}
}
