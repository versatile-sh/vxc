// Package sa1012 is staticcheck's SA1012: a nil passed where a function takes its context.Context.
package sa1012

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a call whose first argument is nil and whose callee takes a context.Context first, with both fixes.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1012",
	Doc:      "A nil context.Context is being passed to a function, consider using context.TODO instead",
	URL:      "https://staticcheck.dev/docs/checks/#SA1012",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const message = "do not pass a nil Context, even if a function permits it; pass context.TODO if you are unsure about which Context to use"

var replacements = []string{"TODO", "Background"}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	null := types.Universe.Lookup("nil")
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) == 0 {
			return
		}
		id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
		if !ok || id.Name != "nil" || pass.TypesInfo.ObjectOf(id) != null {
			return
		}
		fn := check.Func(pass.TypesInfo, call.Fun)
		if fn == nil {
			return
		}
		params := fn.Type().(*types.Signature).Params()
		if params.Len() == 0 || !check.TypeNamed(params.At(0).Type(), "context.Context") {
			return
		}
		var fixes []analysis.SuggestedFix
		for _, name := range replacements {
			text := check.Render(pass.Fset, &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "context"}, Sel: &ast.Ident{Name: name}}})
			fixes = append(fixes, analysis.SuggestedFix{
				Message:   "Use context." + name,
				TextEdits: []analysis.TextEdit{{Pos: call.Args[0].Pos(), End: call.Args[0].End(), NewText: []byte(text)}},
			})
		}
		r.Report(call.Args[0], message, fixes...)
	})
	return nil, nil
}
