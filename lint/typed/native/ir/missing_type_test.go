package ir_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

func TestAComparisonWithNoRecordedTypeDoesNotPanic(t *testing.T) {
	const src = "package p\n\nfunc F(a, b int) {\n\tif a == b {\n\t}\n}\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: make(map[ast.Expr]types.TypeAndValue), Defs: make(map[*ast.Ident]types.Object), Uses: make(map[*ast.Ident]types.Object)}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	var cmp *ast.BinaryExpr
	ast.Inspect(file, func(n ast.Node) bool {
		b, ok := n.(*ast.BinaryExpr)
		if ok && b.Op == token.EQL {
			cmp = b
		}
		return true
	})
	if cmp == nil {
		t.Fatal("no comparison")
	}
	if info.Types[cmp].Type == nil {
		t.Fatal("the type checker recorded no type")
	}
	delete(info.Types, cmp)
	prog := ir.NewProgram(fset, 0)
	prog.CreatePackage(pkg, []*ast.File{file}, info, false).Build()
}
