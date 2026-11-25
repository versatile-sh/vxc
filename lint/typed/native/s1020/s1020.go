// Package s1020 is staticcheck's S1020: a nil check that a type assertion's second result already implies.
package s1020

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports if _, ok := x.(T); ok && x != nil, and if x != nil { if _, ok := x.(T); ok { ... } }, outside
// generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1020",
	Doc:      "Omit redundant nil check in type assertion",
	URL:      "https://staticcheck.dev/docs/checks/#S1020",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func object(info *types.Info, e ast.Expr) (types.Object, bool) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil, false
	}
	return info.ObjectOf(id), true
}

func asserted(info *types.Info, init ast.Stmt, x func(ast.Expr) (types.Object, bool)) (ok, assert types.Object, matched bool) {
	assign, isAssign := init.(*ast.AssignStmt)
	if !isAssign || len(assign.Lhs) != 2 {
		return nil, nil, false
	}
	if blank, isIdent := ast.Unparen(assign.Lhs[0]).(*ast.Ident); !isIdent || blank.Name != "_" {
		return nil, nil, false
	}
	ok, matched = object(info, assign.Lhs[1])
	if !matched {
		return nil, nil, false
	}
	rhs, one := check.One(assign.Rhs)
	if !one {
		return nil, nil, false
	}
	ta, isAssert := rhs.(*ast.TypeAssertExpr)
	if !isAssert {
		return nil, nil, false
	}
	assert, matched = x(ta.X)
	return ok, assert, matched
}

func notNil(info *types.Info, e ast.Expr, x func(ast.Expr) bool) bool {
	bin, ok := ast.Unparen(e).(*ast.BinaryExpr)
	return ok && bin.Op == token.NEQ && x(bin.X) && check.Builtin(info, bin.Y, "nil")
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	report := func(n *ast.IfStmt, ok, assert types.Object) {
		if r.Generated(n.Pos()) {
			return
		}
		pos, end := check.ShortRange(n)
		pass.Report(analysis.Diagnostic{Pos: pos, End: end, Message: fmt.Sprintf("when %s is true, %s can't be nil", ok.Name(), assert.Name())})
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.IfStmt)
		if ok, assert, matched := asserted(info, stmt.Init, func(e ast.Expr) (types.Object, bool) { return object(info, e) }); matched {
			if cond, isBin := ast.Unparen(stmt.Cond).(*ast.BinaryExpr); isBin && cond.Op == token.LAND {
				isAssert := func(e ast.Expr) bool { return check.Recalls(info, assert, e) }
				if check.Recalls(info, ok, cond.X) && notNil(info, cond.Y, isAssert) || notNil(info, cond.X, isAssert) && check.Recalls(info, ok, cond.Y) {
					report(stmt, ok, assert)
				}
			}
		}
		if stmt.Init != nil || !check.Absent(stmt.Else) || len(stmt.Body.List) != 1 {
			return
		}
		cond, isBin := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
		if !isBin || cond.Op != token.NEQ || !check.Builtin(info, cond.Y, "nil") {
			return
		}
		lhs, matched := object(info, cond.X)
		if !matched {
			return
		}
		inner, isIf := check.Inner(stmt.Body.List[0]).(*ast.IfStmt)
		if !isIf || !check.Absent(inner.Else) {
			return
		}
		ok, _, matched := asserted(info, inner.Init, func(e ast.Expr) (types.Object, bool) { return lhs, check.Recalls(info, lhs, e) })
		if matched && check.Recalls(info, ok, inner.Cond) {
			report(inner, ok, lhs)
		}
	})
	return nil, nil
}
