// Package sa2000 is staticcheck's SA2000: (*sync.WaitGroup).Add as the first statement of the goroutine it waits for.
package sa2000

import (
	"fmt"
	"go/ast"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a call of (*sync.WaitGroup).Add that is the first statement of a function literal started with go.
var Analyzer = &analysis.Analyzer{
	Name:     "SA2000",
	Doc:      "'(*sync.WaitGroup).Add' called inside the goroutine, leading to a race condition",
	URL:      "https://staticcheck.dev/docs/checks/#SA2000",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var add = check.NewSymbols("(*sync.WaitGroup).Add")

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	visible := sync.OnceValue(func() bool { return check.Visible(pass, "sync") })
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.GoStmt)(nil)}, func(n ast.Node) {
		lit, ok := ast.Unparen(n.(*ast.GoStmt).Call.Fun).(*ast.FuncLit)
		if !ok || len(lit.Body.List) == 0 {
			return
		}
		first, ok := check.Inner(lit.Body.List[0]).(*ast.ExprStmt)
		if !ok {
			return
		}
		call, ok := ast.Unparen(first.X).(*ast.CallExpr)
		if !ok || add.Of(info, call.Fun) == "" || !visible() {
			return
		}
		pass.Report(analysis.Diagnostic{Pos: call.Pos(), End: call.End(),
			Message: fmt.Sprintf("should call %s before starting the goroutine to avoid a race", check.Render(pass.Fset, call))})
	})
	return nil, nil
}
