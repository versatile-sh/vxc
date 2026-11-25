// Package qf1009 is staticcheck's QF1009: two time.Time values compared with ==.
package qf1009

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a == b where both operands are of type time.Time, with the fix that calls a.Equal(b).
var Analyzer = &analysis.Analyzer{
	Name:     "QF1009",
	Doc:      "Use time.Time.Equal instead of == operator",
	URL:      "https://staticcheck.dev/docs/checks/#QF1009",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL {
			return
		}
		if !check.TypeNamed(info.TypeOf(bin.X), "time.Time") || !check.TypeNamed(info.TypeOf(bin.Y), "time.Time") {
			return
		}
		equal := &ast.CallExpr{Fun: &ast.SelectorExpr{X: bin.X, Sel: &ast.Ident{Name: "Equal"}}, Args: []ast.Expr{bin.Y}}
		r.Report(bin, "probably want to use time.Time.Equal instead",
			analysis.SuggestedFix{Message: "Use time.Time.Equal method", TextEdits: []analysis.TextEdit{{Pos: bin.Pos(), End: bin.End(), NewText: []byte(check.Render(pass.Fset, equal))}}})
	})
	return nil, nil
}
