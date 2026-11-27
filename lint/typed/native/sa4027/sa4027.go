// Package sa4027 is staticcheck's SA4027: a change made to the copy that (*net/url.URL).Query returns.
package sa4027

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports u.Query().Add, Del and Set on a *net/url.URL.
var Analyzer = rule.Typed{
	Name:     "SA4027",
	Doc:      "(*net/url.URL).Query returns a copy, modifying it doesn't change the URL",
	URL:      "https://staticcheck.dev/docs/checks/#SA4027",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

var modifiers = map[string]bool{"Add": true, "Del": true, "Set": true}

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		modify, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !modifiers[modify.Sel.Name] {
			return
		}
		query, ok := ast.Unparen(modify.X).(*ast.CallExpr)
		if !ok || len(query.Args) != 0 {
			return
		}
		sel, ok := ast.Unparen(query.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Query" {
			return
		}
		ptr, ok := types.Unalias(pass.TypesInfo.TypeOf(ast.Unparen(sel.X))).(*types.Pointer)
		if ok && check.TypeNamed(ptr.Elem(), "net/url.URL") {
			r.Report(call, "(*net/url.URL).Query returns a copy, modifying it doesn't change the URL")
		}
	})
	return nil
}
