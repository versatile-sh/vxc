package cover

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/gitdiff"
)

func (ix *Index) keyWalk(tested string) string {
	var reach map[string]bool
	if t, ok := ix.byPath[tested+".test"]; ok && !ix.whole {
		reach = maps.Clone(ix.mains)
		if !ix.reach(t, reach) {
			reach = nil
		}
	}
	h := sha256.New()
	for i, f := range ix.tree.Files {
		if d := ix.goDirs[i]; reach != nil && d != "" && ix.loaded[d] && !reach[d] {
			continue
		}
		fmt.Fprintf(h, "%s\x00%s\n", f.Path, f.Sum)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func synth(nPkg, filesPer, nMain int) (gitdiff.Tree, []*load.Package, []string) {
	root := "/nonexistent/bench"
	pk := make([]*load.Package, nPkg)
	var pkgs []*load.Package
	tree := gitdiff.Tree{Root: root}
	for i := range nPkg {
		p := &load.Package{ImportPath: fmt.Sprintf("ex.com/p%d", i), Name: "p", Dir: fmt.Sprintf("%s/p%04d", root, i)}
		for j := 1; j <= 8 && i-j*7 >= 0; j++ {
			p.Imported = append(p.Imported, pk[i-j*7])
		}
		pk[i] = p
		pkgs = append(pkgs, p)
		for f := range filesPer {
			name := fmt.Sprintf("f%02d.dat", f)
			if f == 0 {
				name = "a.go"
			}
			tree.Files = append(tree.Files, gitdiff.File{Path: fmt.Sprintf("p%04d/%s", i, name), Sum: fmt.Sprintf("git:%040d", i*100+f)})
		}
	}
	pkgs = append(pkgs, &load.Package{ImportPath: "ex.com/cmd", Name: "main", Dir: root + "/cmd", Imported: pk[:5]})
	tree.Files = append(tree.Files, gitdiff.File{Path: "cmd/main.go", Sum: "git:x"})
	var tested []string
	for k := range nMain {
		base := pk[(k*5+3)%nPkg]
		pkgs = append(pkgs, &load.Package{ImportPath: base.ImportPath + ".test", Name: "main", Dir: base.Dir, Imported: []*load.Package{base}})
		tested = append(tested, base.ImportPath)
	}
	return tree, pkgs, tested
}

func TestKeyPartitionsAsTheWalk(t *testing.T) {
	tree, pkgs, tested := synth(120, 6, 40)
	base := New(tree, pkgs)
	for _, edit := range []int{0, 1, 6, 7, 13, 300, 715, len(tree.Files) - 1} {
		t2 := tree
		t2.Files = append([]gitdiff.File(nil), tree.Files...)
		t2.Files[edit].Sum += "x"
		next := New(t2, pkgs)
		for _, p := range tested {
			wantChanged := base.keyWalk(p) != next.keyWalk(p)
			if gotChanged := base.Key(p) != next.Key(p); gotChanged != wantChanged {
				t.Fatalf("edit %d (%s), %s: key changed %v, walk key changed %v", edit, tree.Files[edit].Path, p, gotChanged, wantChanged)
			}
		}
	}
}

func BenchmarkKey(b *testing.B) {
	tree, pkgs, tested := synth(1500, 18, 300)
	ix := New(tree, pkgs)
	b.ResetTimer()
	for range b.N {
		for _, p := range tested {
			_ = ix.Key(p)
		}
	}
}

func BenchmarkKeyWalk(b *testing.B) {
	tree, pkgs, tested := synth(1500, 18, 300)
	ix := New(tree, pkgs)
	b.ResetTimer()
	for range b.N {
		for _, p := range tested {
			_ = ix.keyWalk(p)
		}
	}
}
