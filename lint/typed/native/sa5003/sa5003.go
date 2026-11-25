// Package sa5003 is staticcheck's SA5003: a defer inside a for loop without a condition that nothing leaves.
package sa5003

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports every defer statement inside a for loop without a condition whose body, function literals aside,
// holds no return and no break.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5003",
	Doc:      "Defers in infinite loops will never execute",
	URL:      "https://staticcheck.dev/docs/checks/#SA5003",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.ForStmt)
		if loop.Cond != nil {
			return
		}
		mightExit := false
		var defers []ast.Stmt
		ast.Inspect(loop.Body, func(node ast.Node) bool {
			switch stmt := node.(type) {
			case *ast.ReturnStmt:
				mightExit = true
				return false
			case *ast.BranchStmt:
				if stmt.Tok == token.BREAK {
					mightExit = true
					return false
				}
			case *ast.DeferStmt:
				defers = append(defers, stmt)
			case *ast.FuncLit:
				return false
			}
			return true
		})
		if mightExit {
			return
		}
		for _, stmt := range defers {
			pass.Report(analysis.Diagnostic{Pos: stmt.Pos(), End: stmt.End(), Message: "defers in this infinite loop will never run"})
		}
	})
	return nil, nil
}
