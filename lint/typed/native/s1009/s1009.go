// Package s1009 is staticcheck's S1009: a nil check before len, which is zero for nil slices, maps and channels.
package s1009

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x == nil || len(x) == 0 and x != nil && len(x) > 0 and their variants, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1009",
	Doc:      "Omit redundant nil check on slices, maps, and channels",
	URL:      "https://staticcheck.dev/docs/checks/#S1009",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func constZero(info *types.Info, e ast.Expr) (isConst, isZero bool) {
	if _, ok := e.(*ast.BasicLit); ok {
		v, ok := check.IntegerLiteral(info, e)
		return true, ok && constant.Compare(v, token.EQL, constant.MakeInt64(0))
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return false, false
	}
	c, ok := info.ObjectOf(id).(*types.Const)
	if !ok {
		return false, false
	}
	return true, c.Val().Kind() == constant.Int && c.Val().String() == "0"
}

func redundant(eqNil bool, rhsOp token.Token, isZero bool) bool {
	if eqNil {
		switch rhsOp {
		case token.EQL:
			return isZero
		case token.LEQ:
			return true
		case token.LSS:
			return !isZero
		}
		return false
	}
	switch rhsOp {
	case token.EQL, token.GEQ:
		return !isZero
	case token.NEQ:
		return isZero
	case token.GTR:
		return true
	}
	return false
}

func nilType(t types.Type) (string, bool) {
	terms := check.Terms(t)
	if len(terms) == 0 {
		return "", false
	}
	name := ""
	for _, u := range terms {
		switch u.(type) {
		case *types.Slice:
			name = "nil slices"
		case *types.Map:
			name = "nil maps"
		case *types.Chan:
			name = "nil channels"
		case *types.Pointer, *types.TypeParam:
			return "", false
		default:
			panic(fmt.Sprintf("unhandled type %T", u))
		}
	}
	return name, true
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		outer := n.(*ast.BinaryExpr)
		if outer.Op != token.LAND && outer.Op != token.LOR {
			return
		}
		left, ok := ast.Unparen(outer.X).(*ast.BinaryExpr)
		if !ok || left.Op != token.EQL && left.Op != token.NEQ {
			return
		}
		right, ok := ast.Unparen(outer.Y).(*ast.BinaryExpr)
		if !ok {
			return
		}
		call, ok := ast.Unparen(right.X).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !check.Builtin(info, call.Fun, "len") {
			return
		}
		x := ast.Unparen(left.X)
		if !check.Same(x, call.Args[0]) {
			return
		}
		eqNil := outer.Op == token.LOR
		if check.MayHaveSideEffects(x) || eqNil != (left.Op == token.EQL) {
			return
		}
		if !info.Types[ast.Unparen(left.Y)].IsNil() {
			return
		}
		isConst, isZero := constZero(info, ast.Unparen(right.Y))
		if !isConst || !redundant(eqNil, right.Op, isZero) {
			return
		}
		name, ok := nilType(info.TypeOf(x))
		if ok {
			r.ReportHandwritten(outer, fmt.Sprintf("should omit nil check; len() for %s is defined as zero", name))
		}
	})
	return nil, nil
}
