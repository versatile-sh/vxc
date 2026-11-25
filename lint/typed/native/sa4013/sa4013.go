// Package sa4013 is staticcheck's SA4013: a boolean negated twice.
package sa4013

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports !!x, parentheses included, with the fixes that keep one negation or none.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4013",
	Doc:      "Negating a boolean twice (!!b) is the same as writing b. This is either redundant, or a typo.",
	URL:      "https://staticcheck.dev/docs/checks/#SA4013",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func replace(pass *analysis.Pass, old, new ast.Node, message string) analysis.SuggestedFix {
	return analysis.SuggestedFix{Message: message, TextEdits: []analysis.TextEdit{{Pos: old.Pos(), End: old.End(), NewText: []byte(check.Render(pass.Fset, new))}}}
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.UnaryExpr)(nil)}, func(n ast.Node) {
		outer := n.(*ast.UnaryExpr)
		if outer.Op != token.NOT {
			return
		}
		single, ok := ast.Unparen(outer.X).(*ast.UnaryExpr)
		if !ok || single.Op != token.NOT {
			return
		}
		r.Report(outer, "negating a boolean twice has no effect; is this a typo?",
			replace(pass, outer, single, "Turn into single negation"),
			replace(pass, outer, ast.Unparen(single.X), "Remove double negation"))
	})
	return nil, nil
}
