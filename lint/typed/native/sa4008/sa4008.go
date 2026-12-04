// Package sa4008 is staticcheck's SA4008: the variable in the loop condition never changes.
package sa4008

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports the condition of a three-clause for loop whose variable, declared by the init statement, has the
// same value on every iteration.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4008",
	Doc:      "The variable in the loop condition never changes, are you incrementing the wrong variable?",
	URL:      "https://staticcheck.dev/docs/checks/#SA4008",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		if source := fn.Source(); source != nil {
			ast.Inspect(source, func(node ast.Node) bool {
				if loop, ok := node.(*ast.ForStmt); ok {
					condition(pass, fn, loop)
				}
				return true
			})
		}
	}
	return nil, nil
}

func condition(pass *analysis.Pass, fn *ir.Function, loop *ast.ForStmt) {
	if loop.Init == nil || loop.Cond == nil || loop.Post == nil {
		return
	}
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return
	}
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok {
		return
	}
	x, ok := cond.X.(*ast.Ident)
	if !ok {
		return
	}
	lhs, ok := init.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}
	if pass.TypesInfo.ObjectOf(x) != pass.TypesInfo.ObjectOf(lhs) {
		return
	}
	if _, ok := loop.Post.(*ast.IncDecStmt); !ok {
		return
	}
	v, isAddr := fn.ValueForExpr(cond.X)
	if v == nil || isAddr {
		return
	}
	switch v.(type) {
	case *ir.Phi, *ir.Load:
		return
	}
	irreport.Report(pass, cond, "variable in loop condition never changes")
}
