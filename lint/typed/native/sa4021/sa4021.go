// Package sa4021 is staticcheck's SA4021: append called with nothing to append.
package sa4021

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a call of the builtin append with one argument, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4021",
	Doc:      `"x = append(y)" is equivalent to "x = y"`,
	URL:      "https://staticcheck.dev/docs/checks/#SA4021",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	builtin := types.Universe.Lookup("append")
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if ok && id.Name == "append" && len(call.Args) == 1 && pass.TypesInfo.ObjectOf(id) == builtin {
			r.ReportHandwritten(call, "x = append(y) is equivalent to x = y")
		}
	})
	return nil, nil
}
