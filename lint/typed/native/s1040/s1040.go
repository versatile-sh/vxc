// Package s1040 is staticcheck's S1040: a type assertion to the interface type the value already has.
package s1040

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports x.(T) when T is an interface type identical to the type of x, outside generated files.
var Analyzer = rule.Typed{
	Name:     "S1040",
	Doc:      "Type assertion to current type",
	URL:      "https://staticcheck.dev/docs/checks/#S1040",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	info := pass.TypesInfo
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.TypeAssertExpr)(nil)}, func(n ast.Node) {
		expr := n.(*ast.TypeAssertExpr)
		if expr.Type == nil {
			return
		}
		t1 := info.TypeOf(expr.Type)
		if !types.IsInterface(t1) || !types.Identical(t1, info.TypeOf(expr.X)) {
			return
		}
		r.ReportHandwritten(expr, fmt.Sprintf("type assertion to the same type: %s already has type %s", check.Render(pass.Fset, expr.X), check.Render(pass.Fset, expr.Type)))
	})
	return nil
}
