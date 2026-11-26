package sa5008

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const src = "package p\n\ntype T struct {\n\tA int `json:\"a\" json:\"b\" xml:\"x,attr,attr,omitempty,omitempty\" yaml:\"y\" yaml:\"z\" zeta:\"1\" zeta:\"2\" alpha:\"1\" alpha:\"2\"`\n}\n"

func messages(t *testing.T) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	pass := &analysis.Pass{
		Analyzer:  Analyzer,
		Fset:      fset,
		Files:     []*ast.File{f},
		Pkg:       pkg,
		TypesInfo: info,
		ResultOf:  map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New([]*ast.File{f})},
		Report:    func(d analysis.Diagnostic) { got = append(got, d.Message) },
	}
	if _, err := Analyzer.Run(pass); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestEmitsInTagOrder(t *testing.T) {
	want := []string{
		`duplicate struct tag "json"`,
		`invalid XML tag: duplicate option "attr"`,
		`invalid XML tag: duplicate option "omitempty"`,
		`duplicate struct tag "yaml"`,
		`duplicate struct tag "zeta"`,
		`duplicate struct tag "alpha"`,
	}
	for range 50 {
		got := messages(t)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("order differs:\n got %q\nwant %q", got, want)
		}
	}
}
