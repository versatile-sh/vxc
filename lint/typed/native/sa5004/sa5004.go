// Package sa5004 is staticcheck's SA5004: a for loop around a select with an empty default case, which spins.
package sa5004

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the first empty default case of a select that is the whole body of a for loop without init,
// condition or post statement, with the fix that deletes it.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5004",
	Doc:      `"for { select { ..." with an empty default branch spins`,
	URL:      "https://staticcheck.dev/docs/checks/#SA5004",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.ForStmt)
		if loop.Init != nil || loop.Cond != nil || loop.Post != nil {
			return
		}
		sel, ok := check.Inner(loop.Body).(*ast.SelectStmt)
		if !ok {
			return
		}
		for _, c := range sel.Body.List {
			if comm, ok := c.(*ast.CommClause); ok && comm.Comm == nil && len(comm.Body) == 0 {
				pass.Report(analysis.Diagnostic{Pos: comm.Pos(), End: comm.End(),
					Message: "should not have an empty default case in a for+select loop; the loop will spin",
					SuggestedFixes: []analysis.SuggestedFix{{Message: "Remove empty default branch",
						TextEdits: []analysis.TextEdit{{Pos: comm.Pos(), End: comm.End()}}}}})
				break
			}
		}
	})
	return nil, nil
}
