// Package s1019 is staticcheck's S1019: an argument of make that restates its default.
package s1019

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports make(chan T, 0) and make(T, n, n), outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1019",
	Doc:      `Simplify "make" call by omitting redundant arguments`,
	URL:      "https://staticcheck.dev/docs/checks/#S1019",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	builtin := types.Universe.Lookup("make")
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if !ok || id.Name != "make" || len(call.Args) < 2 || len(call.Args) > 3 || pass.TypesInfo.ObjectOf(id) != builtin {
			return
		}
		if pass.Pkg.Path() == "runtime_test" && filepath.Base(pass.Fset.Position(call.Pos()).Filename) == "map_test.go" {
			return
		}
		made, size := ast.Unparen(call.Args[0]), ast.Unparen(call.Args[1])
		if len(call.Args) == 2 {
			if v, ok := check.IntegerLiteral(pass.TypesInfo, size); ok && v.String() == "0" && unbuffered(pass.TypesInfo.TypeOf(made)) {
				r.ReportHandwritten(size, fmt.Sprintf("should use make(%s) instead", check.Render(pass.Fset, made)))
			}
			return
		}
		if check.Same(size, call.Args[2]) {
			r.ReportHandwritten(size, fmt.Sprintf("should use make(%s, %s) instead", check.Render(pass.Fset, made), check.Render(pass.Fset, size)))
		}
	})
	return nil, nil
}

func unbuffered(t types.Type) bool {
	core := t.Underlying()
	if _, constraint := core.(*types.Interface); constraint {
		core = typeutil.CoreType(t).Underlying()
	}
	_, ok := core.(*types.Chan)
	return ok
}
