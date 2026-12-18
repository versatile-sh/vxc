package app

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
)

func sortLinks(link []*load.Package, book *cost.Book, slots int, scheduled bool) {
	later := closureSizes
	if scheduled {
		later = testBytes
		if debug.Enabled() {
			debug.Event("test.link", "order", fmt.Sprintf("%d packages have no recorded time, for %d slots; those with the largest test files are built first", unknownTimes(link, book), slots))
		}
	}
	size := later(link)
	slices.SortStableFunc(link, func(a, b *load.Package) int {
		return cmp.Or(book.Compare(a.ImportPath, b.ImportPath), size[b]-size[a])
	})
}

func unknownTimes(link []*load.Package, book *cost.Book) int {
	n := 0
	for _, p := range link {
		if _, ok := book.Get(p.ImportPath); !ok {
			n++
		}
	}
	return n
}

func testBytes(pkgs []*load.Package) map[*load.Package]int {
	out := make(map[*load.Package]int, len(pkgs))
	for _, p := range pkgs {
		for _, name := range slices.Concat(p.TestGoFiles, p.XTestGoFiles) {
			if info, err := os.Stat(filepath.Join(p.Dir, name)); err == nil {
				out[p] += int(info.Size())
			}
		}
	}
	return out
}

func closureSizes(pkgs []*load.Package) map[*load.Package]int {
	out := map[*load.Package]int{}
	for _, p := range pkgs {
		seen := map[*load.Package]bool{}
		var walk func(q *load.Package)
		walk = func(q *load.Package) {
			if seen[q] {
				return
			}
			seen[q] = true
			for _, d := range q.Imported {
				walk(d)
			}
		}
		walk(p)
		out[p] = len(seen)
	}
	return out
}
