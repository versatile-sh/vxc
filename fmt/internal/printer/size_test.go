package printer

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func TestShortcutSizeMatchesSubPrinter(t *testing.T) {
	root := os.Getenv("VX_PRINT_CORPUS")
	if testing.Short() || root == "" {
		t.Skip("set VX_PRINT_CORPUS to a directory of Go files")
	}
	vp := &syntax.Parser{Bodies: syntax.All}
	var pr Printer
	leaves := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, ok := parsed(vp, src)
		if !ok {
			return nil
		}
		pr.src.reset(f)
		p := newPrinter(0, &pr.src)
		for id := range f.Kind {
			n := vx.NodeID(id)
			if k := f.Kind[n]; k != vx.KindIdent && k != vx.KindBasicLit && k != vx.KindKeyValueExpr {
				continue
			}
			got := p.nodeSize(n, infinity-1)
			if got > infinity-1 {
				got = infinity
			}
			leaves++
			sub := pr.src.subPrinter()
			want := infinity
			if sizeOnOneLine(sub, n) {
				want = trimmedLen(sub.output)
			}
			pr.src.release(sub)
			if got != want {
				t.Fatalf("%s: node %d (%v): shortcut size %d, sub-printer %d", path, n, f.Kind[n], got, want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("leaves=%d", leaves)
}
