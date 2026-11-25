package shared_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
)

func pass(t *testing.T, files map[string]string) *analysis.Pass {
	t.Helper()
	fset := token.NewFileSet()
	var out []*ast.File
	for name, src := range files {
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return &analysis.Pass{Fset: fset, Files: out}
}

func TestSourcesNamesTheOriginalFilesOfACgoPackage(t *testing.T) {
	p := pass(t, map[string]string{
		"/cache/ab/x.cgo1.go":       "//line /src/x.go:1:1\npackage p\n\nfunc f() {}\n",
		"/cache/ab/_cgo_gotypes.go": "//line /cache/ab/_cgo_gotypes.go:1\npackage p\n",
		"/src/plain.go":             "package p\n\nfunc g() {}\n",
	})
	got := shared.Sources(p)
	if len(got) != 2 || got["/src/x.go"] == nil || got["/src/plain.go"] == nil {
		t.Fatalf("sources = %v", got)
	}
	pos := got["/src/x.go"].Pos(3, 6)
	if want := p.Fset.Position(pos); want.Filename != "/src/x.go" || want.Line != 3 || want.Column != 6 {
		t.Fatalf("position = %v", want)
	}
	pos = got["/src/plain.go"].Pos(3, 6)
	if want := p.Fset.Position(pos); want.Filename != "/src/plain.go" || want.Line != 3 || want.Column != 6 {
		t.Fatalf("position = %v", want)
	}
	if got["/src/x.go"].Pos(99, 1).IsValid() {
		t.Fatal("a line past the file has a position")
	}
}
