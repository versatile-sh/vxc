package errorlint_test

import (
	"bytes"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/errorlint"
)

const source = `package p

import (
	"errors"
	"fmt"
	"io"
)

type myErr struct{}

func (*myErr) Error() string { return "" }

func f(err error) error {
	switch err {
	case io.EOF, nil:
		return nil
	}
	switch e := err.(type) {
	case nil:
	case *myErr, interface{ Timeout() bool }:
		return e
	case interface{ Temporary() bool }:
		if e.Temporary() {
			return errors.New("temporary")
		}
	}
	if e, ok := err.(*myErr); ok {
		return e
	}
	if err == io.ErrUnexpectedEOF {
		return nil
	}
	return fmt.Errorf("wrapped: %v", err)
}
`

func TestTheTreeSharedWithOtherAnalyzersIsOnlyRead(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Scopes: map[ast.Node]*types.Scope{},
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fset, "source", nil)}).Check("example.com/p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	dump := func() string {
		var b bytes.Buffer
		if err := ast.Fprint(&b, fset, file, nil); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	before := dump()
	found := 0
	pass := &analysis.Pass{
		Analyzer: errorlint.Analyzer, Fset: fset, Files: []*ast.File{file}, Pkg: pkg, TypesInfo: info,
		Report: func(analysis.Diagnostic) { found++ },
	}
	if _, err := errorlint.Analyzer.Run(pass); err != nil {
		t.Fatal(err)
	}
	if found != 5 {
		t.Errorf("%d findings, want one per comparison, switch, assertion and verb", found)
	}
	if dump() != before {
		t.Error("errorlint wrote to the syntax tree that other analyzers read at the same time")
	}
}
