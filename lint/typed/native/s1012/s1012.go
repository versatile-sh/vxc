// Package s1012 is staticcheck's S1012: time.Now().Sub(x) where time.Since(x) says the same.
package s1012

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports time.Now().Sub(x) outside generated files, with the fix that calls time.Since.
var Analyzer = &analysis.Analyzer{
	Name:     "S1012",
	Doc:      "Replace time.Now().Sub(x) with time.Since(x)",
	URL:      "https://staticcheck.dev/docs/checks/#S1012",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	now = check.NewSymbols("time.Now")
	sub = check.NewSymbols("(time.Time).Sub")
)

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "time")) || !check.Visible(pass, "time") {
		return nil, nil
	}
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || len(call.Args) != 1 || check.Rejects(sel.Sel.Name != "Sub") {
			return
		}
		start := now.Calls(pass.TypesInfo, sel.X)
		if start == nil || len(start.Args) != 0 || sub.Of(pass.TypesInfo, sel.Sel) == "" {
			return
		}
		since := &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "time"}, Sel: &ast.Ident{Name: "Since"}}, Args: []ast.Expr{ast.Unparen(call.Args[0])}}
		r.ReportHandwritten(call, "should use time.Since instead of time.Now().Sub",
			analysis.SuggestedFix{Message: "Replace with call to time.Since", TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(check.Render(pass.Fset, since))}}})
	})
	return nil, nil
}
