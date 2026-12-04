// Package sa4018 is staticcheck's SA4018: a variable assigned to itself.
package sa4018

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/facts/purity"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports an assignment of an expression to the same expression, written the same way and without side
// effects, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4018",
	Doc:      "Self-assignment of variables",
	URL:      "https://staticcheck.dev/docs/checks/#SA4018",
	Requires: []*analysis.Analyzer{inspect.Analyzer, purity.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	pure := pass.ResultOf[purity.Analyzer].(*purity.Lookup)
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.AssignStmt)(nil)}, func(node ast.Node) {
		assign := node.(*ast.AssignStmt)
		if assign.Tok != token.ASSIGN || len(assign.Lhs) != len(assign.Rhs) {
			return
		}
		for i, lhs := range assign.Lhs {
			rhs := assign.Rhs[i]
			if reflect.TypeOf(lhs) != reflect.TypeOf(rhs) {
				continue
			}
			if check.Rejects(!check.Same(lhs, rhs)) {
				continue
			}
			if purity.MayHaveSideEffects(pass.TypesInfo, lhs, pure) || purity.MayHaveSideEffects(pass.TypesInfo, rhs, pure) {
				continue
			}
			rlh := check.Render(pass.Fset, lhs)
			rrh := check.Render(pass.Fset, rhs)
			if rlh == rrh {
				r.ReportHandwritten(assign, fmt.Sprintf("self-assignment of %s to %s", rrh, rlh))
			}
		}
	})
	return nil, nil
}
