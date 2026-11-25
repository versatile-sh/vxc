// Package s1037 is staticcheck's S1037: a select with one case that receives from time.After, which time.Sleep says.
package s1037

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports select { case <-time.After(d): ... } outside generated files, with the fix that calls
// time.Sleep(d) when the case has no statements.
var Analyzer = &analysis.Analyzer{
	Name:     "S1037",
	Doc:      "Elaborate way of sleeping",
	URL:      "https://staticcheck.dev/docs/checks/#S1037",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var after = check.NewSymbols("time.After")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "time")) || !check.Visible(pass, "time") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.SelectStmt)(nil)}, func(n ast.Node) {
		sel := n.(*ast.SelectStmt)
		if len(sel.Body.List) != 1 {
			return
		}
		clause := sel.Body.List[0].(*ast.CommClause)
		comm, ok := clause.Comm.(*ast.ExprStmt)
		if !ok {
			return
		}
		recv, ok := ast.Unparen(comm.X).(*ast.UnaryExpr)
		if !ok || recv.Op != token.ARROW {
			return
		}
		timer := after.Calls(info, recv.X)
		if timer == nil {
			return
		}
		arg, ok := check.One(timer.Args)
		if !ok || r.Generated(sel.Pos()) {
			return
		}
		d := analysis.Diagnostic{Pos: sel.Pos(), End: sel.Pos() + token.Pos(len("select")), Message: "should use time.Sleep instead of elaborate way of sleeping"}
		if len(clause.Body) == 0 {
			sleep := &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "time"}, Sel: &ast.Ident{Name: "Sleep"}}, Args: []ast.Expr{arg}}
			d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Use time.Sleep", TextEdits: []analysis.TextEdit{{Pos: sel.Pos(), End: sel.End(), NewText: []byte(check.Render(pass.Fset, sleep))}}}}
		}
		pass.Report(d)
	})
	return nil, nil
}
