// Package sa9001 is staticcheck's SA9001: a defer inside a loop over a channel.
package sa9001

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports each defer in the body of a range loop over a channel, unless the body returns, or its last break
// or continue in source order is a break.
var Analyzer = rule.Typed{
	Name:     "SA9001",
	Doc:      "Defers in range loops may not run when you expect them to",
	URL:      "https://staticcheck.dev/docs/checks/#SA9001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.RangeStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.RangeStmt)
		if _, ok := typeutil.CoreType(pass.TypesInfo.TypeOf(loop.X)).(*types.Chan); !ok {
			return
		}
		var defers []*ast.DeferStmt
		exits := false
		ast.Inspect(loop.Body, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.DeferStmt:
				defers = append(defers, stmt)
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				exits = true
			case *ast.BranchStmt:
				exits = stmt.Tok == token.BREAK
			}
			return true
		})
		if exits {
			return
		}
		for _, d := range defers {
			pass.Report(rule.Diagnostic{Pos: d.Pos(), End: d.End(), Message: "defers in this range loop won't run unless the channel gets closed"})
		}
	})
	return nil
}
