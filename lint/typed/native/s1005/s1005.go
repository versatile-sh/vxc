// Package s1005 is staticcheck's S1005: an assignment to the blank identifier that can be left out.
package s1005

import (
	"go/ast"
	"go/token"
	"go/types"
	"go/version"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x, _ = <-ch, _ = <-ch and the blank key or value of a range statement, outside generated files, each
// with the fix that drops the blank identifier.
var Analyzer = &analysis.Analyzer{
	Name:     "S1005",
	Doc:      "Drop unnecessary use of the blank identifier",
	URL:      "https://staticcheck.dev/docs/checks/#S1005",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const message = "unnecessary assignment to the blank identifier"

func blank(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && id.Name == "_"
}

func receives(rhs []ast.Expr) (*ast.UnaryExpr, bool) {
	if len(rhs) != 1 {
		return nil, false
	}
	recv, ok := ast.Unparen(rhs[0]).(*ast.UnaryExpr)
	return recv, ok && recv.Op == token.ARROW
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	ins := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	ins.Preorder([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)
		recv, ok := receives(assign.Rhs)
		if !ok {
			return
		}
		switch {
		case len(assign.Lhs) == 2 && blank(assign.Lhs[1]):
			short := *assign
			short.Lhs = short.Lhs[0:1]
			r.ReportHandwritten(assign, message, fix("Remove assignment to blank identifier", assign.Pos(), assign.End(), []byte(check.Render(pass.Fset, &short))))
		case len(assign.Lhs) == 1 && blank(assign.Lhs[0]):
			r.ReportHandwritten(assign, message, fix("Simplify channel receive operation", assign.Pos(), assign.End(), []byte(check.Render(pass.Fset, recv))))
		}
	})
	ins.Preorder([]ast.Node{(*ast.RangeStmt)(nil)}, func(n ast.Node) {
		rs := n.(*ast.RangeStmt)
		if _, ok := pass.TypesInfo.TypeOf(rs.X).Underlying().(*types.Signature); ok {
			return
		}
		key, value := ident(rs.Key), ident(rs.Value)
		if !key && !value {
			return
		}
		if version.Compare("go1.4", check.LanguageVersion(pass, rs.Pos())) == 1 {
			return
		}
		if rs.Value == nil && key {
			r.ReportHandwritten(rs.Key, message, fix("Remove assignment to blank identifier", rs.Key.Pos(), rs.TokPos+1, nil))
		}
		if key && value {
			r.ReportHandwritten(rs.Key, message, fix("Remove assignment to blank identifier", rs.Key.Pos(), rs.TokPos+1, nil))
		}
		if !key && value {
			r.ReportHandwritten(rs.Value, message, fix("Remove assignment to blank identifier", rs.Key.End(), rs.Value.End(), nil))
		}
	})
	return nil, nil
}

func ident(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}

func fix(message string, pos, end token.Pos, text []byte) analysis.SuggestedFix {
	return analysis.SuggestedFix{Message: message, TextEdits: []analysis.TextEdit{{Pos: pos, End: end, NewText: text}}}
}
