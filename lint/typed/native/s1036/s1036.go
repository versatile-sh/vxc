// Package s1036 is staticcheck's S1036: a map lookup guarding an update the zero value already handles.
package s1036

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports if _, ok := m[k]; ok { m[k] = append(m[k], v) } else { m[k] = []T{v} } and the += and ++ forms,
// with the fix that keeps only the update.
var Analyzer = &analysis.Analyzer{
	Name:     "S1036",
	Doc:      "Unnecessary guard around map access",
	URL:      "https://staticcheck.dev/docs/checks/#S1036",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func assignment(s ast.Stmt, tok token.Token, index ast.Expr) (*ast.AssignStmt, bool) {
	assign, ok := s.(*ast.AssignStmt)
	if !ok || assign.Tok != tok || len(assign.Lhs) != 1 || !check.Same(index, assign.Lhs[0]) {
		return nil, false
	}
	return assign, true
}

func appended(info *types.Info, set, otherwise ast.Stmt, index ast.Expr) bool {
	assign, ok := assignment(set, token.ASSIGN, index)
	if !ok {
		return false
	}
	rhs, ok := check.One(assign.Rhs)
	if !ok {
		return false
	}
	call, ok := rhs.(*ast.CallExpr)
	if !ok || !check.Builtin(info, call.Fun, "append") || len(call.Args) == 0 || !check.Same(index, call.Args[0]) {
		return false
	}
	values := call.Args[1:]
	other, ok := assignment(otherwise, token.ASSIGN, index)
	if !ok {
		return false
	}
	rhs, ok = check.One(other.Rhs)
	if !ok {
		return false
	}
	lit, ok := rhs.(*ast.CompositeLit)
	return ok && check.Same(values, lit.Elts)
}

func added(set, otherwise ast.Stmt, index ast.Expr) bool {
	assign, ok := assignment(set, token.ADD_ASSIGN, index)
	if !ok {
		return false
	}
	other, ok := assignment(otherwise, token.ASSIGN, index)
	return ok && check.Same(assign.Rhs, other.Rhs)
}

func incremented(info *types.Info, set, otherwise ast.Stmt, index ast.Expr) bool {
	inc, ok := set.(*ast.IncDecStmt)
	if !ok || inc.Tok != token.INC || !check.Same(index, inc.X) {
		return false
	}
	other, ok := assignment(otherwise, token.ASSIGN, index)
	if !ok {
		return false
	}
	rhs, ok := check.One(other.Rhs)
	if !ok {
		return false
	}
	v, ok := check.IntegerLiteral(info, rhs)
	return ok && v.String() == constant.MakeInt64(1).String()
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.IfStmt)
		init, ok := stmt.Init.(*ast.AssignStmt)
		if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 2 {
			return
		}
		if blank, ok := ast.Unparen(init.Lhs[0]).(*ast.Ident); !ok || blank.Name != "_" {
			return
		}
		guard, ok := ast.Unparen(init.Lhs[1]).(*ast.Ident)
		if !ok || !check.Same(guard, stmt.Cond) {
			return
		}
		rhs, ok := check.One(init.Rhs)
		if !ok {
			return
		}
		index, ok := rhs.(*ast.IndexExpr)
		if !ok || stmt.Else == nil {
			return
		}
		set, otherwise := check.Inner(stmt.Body), check.Inner(stmt.Else)
		if !appended(info, set, otherwise, index) && !added(set, otherwise, index) && !incremented(info, set, otherwise, index) {
			return
		}
		if check.MayHaveSideEffects(index) {
			return
		}
		pos, end := check.ShortRange(stmt)
		pass.Report(analysis.Diagnostic{
			Pos: pos, End: end,
			Message: "unnecessary guard around map access",
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "Simplify map access",
				TextEdits: []analysis.TextEdit{{Pos: stmt.Pos(), End: stmt.End(), NewText: []byte(check.Render(pass.Fset, set))}},
			}},
		})
	})
	return nil, nil
}
