// Package sa4028 is staticcheck's SA4028: x % 1, which is always zero.
package sa4028

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a remainder by an integer literal of value 1.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4028",
	Doc:      "x % 1 is always zero",
	URL:      "https://staticcheck.dev/docs/checks/#SA4028",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.REM {
			return
		}
		if v, ok := check.IntegerLiteral(pass.TypesInfo, bin.Y); ok && v.String() == "1" {
			r.Report(bin, "x % 1 is always zero")
		}
	})
	return nil, nil
}
