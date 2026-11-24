package goprinter_test

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/parser"
	stdprinter "go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/internal/goprinter"
)

const normalizeNumbers = 1 << 30

var (
	std  = stdprinter.Config{Mode: stdprinter.UseSpaces | stdprinter.TabIndent | normalizeNumbers, Tabwidth: 8}
	ours = goprinter.Config{Mode: goprinter.UseSpaces | goprinter.TabIndent | normalizeNumbers, Tabwidth: 8}
)

func TestPrintsAsGoPrinter(t *testing.T) {
	root := os.Getenv("VX_PRINT_CORPUS")
	if root == "" {
		root = filepath.Join(build.Default.GOROOT, "src", "go")
	}
	var files, diff int
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, fumpt := range []bool{false, true} {
			want, ok := render(src, fumpt, func(b *bytes.Buffer, fs *token.FileSet, f *ast.File) error { return std.Fprint(b, fs, f) })
			if !ok {
				return nil
			}
			got, _ := render(src, fumpt, func(b *bytes.Buffer, fs *token.FileSet, f *ast.File) error { return ours.Fprint(b, fs, f) })
			files++
			if !bytes.Equal(want, got) {
				diff++
				if diff <= 5 {
					t.Errorf("%s (gofumpt %v): differs from go/printer", path, fumpt)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("prints=%d differ=%d", files, diff)
}

func render(src []byte, fumpt bool, fprint func(*bytes.Buffer, *token.FileSet, *ast.File) error) ([]byte, bool) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, false
	}
	ast.SortImports(fset, f)
	if fumpt {
		gofumpt.File(fset, f, gofumpt.Options{LangVersion: "go1.24"})
	}
	var buf bytes.Buffer
	if err := fprint(&buf, fset, f); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}
