// Package sa3001 is staticcheck's SA3001: assigning to b.N in a benchmark.
package sa3001

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports b.N = v where b is a *testing.B.
var Analyzer = &analysis.Analyzer{
	Name:     "SA3001",
	Doc:      "Assigning to b.N in benchmarks distorts the results",
	URL:      "https://staticcheck.dev/docs/checks/#SA3001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)
		if assign.Tok != token.ASSIGN || len(assign.Rhs) != 1 {
			return
		}
		lhs, ok := check.One(assign.Lhs)
		if !ok {
			return
		}
		sel, ok := lhs.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "N" {
			return
		}
		ptr, ok := types.Unalias(pass.TypesInfo.TypeOf(ast.Unparen(sel.X))).(*types.Pointer)
		if !ok || !check.TypeNamed(ptr.Elem(), "testing.B") {
			return
		}
		r.Report(assign, fmt.Sprintf("should not assign to %s", check.Render(pass.Fset, sel)))
	})
	return nil, nil
}
