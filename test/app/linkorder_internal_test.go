package app

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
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
