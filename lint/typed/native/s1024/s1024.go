// Package s1024 is staticcheck's S1024: t.Sub(time.Now()) where time.Until(t) says the same.
package s1024

import (
	"go/ast"
	"go/version"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports t.Sub(time.Now()) in files whose standard library has time.Until, outside generated files, with
// the fix that calls time.Until when the method is called through a plain selector.
var Analyzer = &analysis.Analyzer{
	Name:     "S1024",
	Doc:      `Replace x.Sub(time.Now()) with time.Until(x)`,
	URL:      "https://staticcheck.dev/docs/checks/#S1024",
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
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		arg, ok := check.One(call.Args)
		if !ok {
			return
		}
		start, ok := arg.(*ast.CallExpr)
		if !ok || len(start.Args) != 0 || check.Rejects(check.Name(call.Fun) != "Sub") {
			return
		}
		if now.Of(info, start.Fun) == "" || sub.Of(info, call.Fun) == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		if version.Compare("go1.8", check.StdlibVersion(pass, call.Pos())) == 1 || r.Generated(call.Pos()) {
			return
		}
		message := "should use time.Until instead of t.Sub(time.Now())"
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			r.Report(call, message)
			return
		}
		until := &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "time"}, Sel: &ast.Ident{Name: "Until"}}, Args: []ast.Expr{sel.X}}
		r.Report(call, message, analysis.SuggestedFix{Message: "Replace with call to time.Until",
			TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(check.Render(pass.Fset, until))}}})
	})
	return nil, nil
}
