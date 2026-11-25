// Package s1033 is staticcheck's S1033: if _, ok := m[k]; ok { delete(m, k) }, where delete alone does the same.
package s1033

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a map lookup that only guards a delete of the same key, outside generated files, with the fix that
// keeps the delete alone.
var Analyzer = &analysis.Analyzer{
	Name:     "S1033",
	Doc:      `Unnecessary guard around call to "delete"`,
	URL:      "https://staticcheck.dev/docs/checks/#S1033",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func guarded(stmt *ast.IfStmt) (ok *ast.Ident, index *ast.IndexExpr, matched bool) {
	assign, isAssign := stmt.Init.(*ast.AssignStmt)
	if !isAssign || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 {
		return nil, nil, false
	}
	if blank, isIdent := ast.Unparen(assign.Lhs[0]).(*ast.Ident); !isIdent || blank.Name != "_" {
		return nil, nil, false
	}
	if ok, matched = ast.Unparen(assign.Lhs[1]).(*ast.Ident); !matched {
		return nil, nil, false
	}
	rhs, one := check.One(assign.Rhs)
	if !one {
		return nil, nil, false
	}
	index, matched = rhs.(*ast.IndexExpr)
	return ok, index, matched
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.IfStmt)
		if !check.Absent(stmt.Else) || len(stmt.Body.List) != 1 {
			return
		}
		ok, index, matched := guarded(stmt)
		if !matched || !check.Same(ok, stmt.Cond) {
			return
		}
		body, isExpr := check.Inner(stmt.Body.List[0]).(*ast.ExprStmt)
		if !isExpr {
			return
		}
		call, isCall := ast.Unparen(body.X).(*ast.CallExpr)
		if !isCall || len(call.Args) != 2 || !check.Builtin(pass.TypesInfo, call.Fun, "delete") {
			return
		}
		if !check.Same(ast.Unparen(index.X), call.Args[0]) || !check.Same(ast.Unparen(index.Index), call.Args[1]) {
			return
		}
		if r.Generated(stmt.Pos()) {
			return
		}
		pos, end := check.ShortRange(stmt)
		pass.Report(analysis.Diagnostic{
			Pos: pos, End: end,
			Message: "unnecessary guard around call to delete",
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "Remove guard",
				TextEdits: []analysis.TextEdit{{Pos: stmt.Pos(), End: stmt.End(), NewText: []byte(check.Render(pass.Fset, call))}},
			}},
		})
	})
	return nil, nil
}
