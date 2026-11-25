// Package sa4025 is staticcheck's SA4025: an integer division of two literals whose result is zero.
package sa4025

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a division of two integer literals that truncates to zero.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4025",
	Doc:      "Integer division of literals that results in zero",
	URL:      "https://staticcheck.dev/docs/checks/#SA4025",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.QUO {
			return
		}
		if _, ok := check.IntegerLiteral(info, bin.X); !ok {
			return
		}
		if _, ok := check.IntegerLiteral(info, bin.Y); !ok {
			return
		}
		val := constant.ToInt(info.Types[bin].Value)
		if v, ok := constant.Uint64Val(val); ok && v == 0 {
			r.Report(bin, fmt.Sprintf("the integer division '%s' results in zero", check.Render(pass.Fset, bin)))
		}
	})
	return nil, nil
}
