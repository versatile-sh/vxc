package check_test

import (
	"go/ast"
	"go/parser"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

func TestCopyExprOwnsItsIndexList(t *testing.T) {
	orig, err := parser.ParseExpr("f[int, string](x)")
	if err != nil {
		t.Fatal(err)
	}
	cp, ok := check.CopyExpr(orig)
	if !ok {
		t.Fatal("copy refused")
	}
	call := orig.(*ast.CallExpr).Fun.(*ast.IndexListExpr)
	dup := cp.(*ast.CallExpr).Fun.(*ast.IndexListExpr)
	before := call.Indices[0]
	dup.Indices[0] = ast.NewIdent("other")
	if call.Indices[0] != before {
		t.Fatal("mutating the copy changed the original")
	}
}

func TestSameToleratesNilBlockOnEitherSide(t *testing.T) {
	var nilBlock *ast.BlockStmt
	empty := &ast.BlockStmt{}
	if !check.Same(nilBlock, nilBlock) {
		t.Error("nil block differs from itself")
	}
	if check.Same(nilBlock, ast.NewIdent("x")) {
		t.Error("nil block equals an identifier")
	}
	_ = check.Same(nilBlock, empty)
	_ = check.Same(empty, nilBlock)
}
