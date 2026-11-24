package goprinter

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShortcutSizeMatchesSizing(t *testing.T) {
	root := os.Getenv("VX_PRINT_CORPUS")
	if root == "" {
		root = filepath.Join(build.Default.GOROOT, "src", "go")
	}
	const maxSize int = 1e6
	cfg := &Config{Mode: RawFormat, sizing: true}
	nodes := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			return nil
		}
		p := newPrinter(cfg, fset, make(map[ast.Node]int))
		defer p.free()
		ast.Inspect(f, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.Ident, *ast.BasicLit, *ast.KeyValueExpr:
			default:
				return true
			}
			nodes++
			got := p.nodeSize(n, maxSize)
			var c sizeCounter
			want := maxSize + 1
			if cfg.fprintOneLine(&c, fset, n, make(map[ast.Node]int)) == nil && !c.hasNewline && c.size <= maxSize {
				want = c.size
			}
			if got != want {
				t.Fatalf("%s: %s: shortcut size %d, printed size %d", path, fset.Position(n.Pos()), got, want)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("nodes=%d", nodes)
}
