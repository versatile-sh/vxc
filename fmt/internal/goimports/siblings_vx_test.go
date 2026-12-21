package goimports

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/parser/syntax"
)

func parsedSibling(name string, src []byte) *sibling {
	f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	s := &sibling{name: name, pkg: f.Name.Name, globals: map[string]bool{}, refs: collectReferences(f)}
	addGlobals(f, s.globals)
	for _, imp := range collectImports(f) {
		s.imports = append(s.imports, *imp)
	}
	return s
}

func TestStoreSiblingMatchesGoParser(t *testing.T) {
	roots := filepath.SplitList(os.Getenv("SIBLING_CORPUS"))
	if len(roots) == 0 {
		roots = []string{"../.."}
	}
	p := syntax.Parser{Bodies: syntax.All}
	compared := 0
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			want := parsedSibling(d.Name(), src)
			got := storeSibling(&p, d.Name(), src)
			if got == nil {
				return nil
			}
			compared++
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: store summary differs", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if compared < 100 {
		t.Fatalf("%d summaries compared", compared)
	}
}

func TestStoreSiblingDropsTheCarriageReturnOfARawImport(t *testing.T) {
	src := []byte("package p\n\nimport qq `example.com/a\rb`\n\nvar _ = qq.Foo\n")
	p := syntax.Parser{Bodies: syntax.All}
	if got, want := storeSibling(&p, "b.go", src), parsedSibling("b.go", src); got == nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("store summary %+v, go/parser %+v", got, want)
	}
}
