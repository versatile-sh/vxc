// Package s1000 is staticcheck's S1000: a select statement with a single case.
package s1000

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a for loop without clauses whose body is a select of one receiving case, and any other select of
// one case, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1000",
	Doc:      "Use plain channel send or receive instead of single-case select",
	URL:      "https://staticcheck.dev/docs/checks/#S1000",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func single(s ast.Stmt) (*ast.SelectStmt, *ast.CommClause) {
	sel, ok := s.(*ast.SelectStmt)
	if !ok || len(sel.Body.List) != 1 {
		return nil, nil
	}
	return sel, sel.Body.List[0].(*ast.CommClause)
}

func receive(e ast.Expr) bool {
	u, ok := ast.Unparen(e).(*ast.UnaryExpr)
	return ok && u.Op == token.ARROW
}

func receives(comm ast.Stmt) bool {
	switch s := comm.(type) {
	case *ast.ExprStmt:
		return receive(s.X)
	case *ast.AssignStmt:
		x, ok := check.One(s.Rhs)
		return ok && receive(x)
	}
	return false
}

func loop(n *ast.ForStmt) *ast.SelectStmt {
	if n.Init != nil || n.Cond != nil || n.Post != nil || len(n.Body.List) != 1 {
		return nil
	}
	sel, clause := single(check.Inner(n.Body.List[0]))
	if sel == nil || !receives(clause.Comm) {
		return nil
	}
	return sel
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	seen := map[*ast.SelectStmt]bool{}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil), (*ast.SelectStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.ForStmt:
			if sel := loop(n); sel != nil {
				seen[sel] = true
				r.ReportHandwritten(n, "should use for range instead of for { select {} }")
			}
		case *ast.SelectStmt:
			if sel, _ := single(n); sel != nil && !seen[sel] && !r.Generated(n.Pos()) {
				pass.Report(analysis.Diagnostic{Pos: n.Pos(), End: n.Pos() + token.Pos(len("select")), Message: "should use a simple channel send/receive instead of select with a single case"})
			}
		}
	})
	return nil, nil
}
