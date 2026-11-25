// Package s1028 is staticcheck's S1028: errors.New(fmt.Sprintf(...)), which fmt.Errorf says directly.
package s1028

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports errors.New with a call to fmt.Sprintf as its only argument, outside generated files, with the fix
// that calls fmt.Errorf with the arguments of fmt.Sprintf.
var Analyzer = &analysis.Analyzer{
	Name:     "S1028",
	Doc:      "Simplify error construction with fmt.Errorf",
	URL:      "https://staticcheck.dev/docs/checks/#S1028",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	newError = check.NewSymbols("errors.New")
	sprintf  = check.NewSymbols("fmt.Sprintf")
)

func run(pass *analysis.Pass) (any, error) {
	for _, path := range []string{"errors", "fmt"} {
		if check.Rejects(!check.Imports(pass.Pkg, path)) || !check.Visible(pass, path) {
			return nil, nil
		}
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		arg, ok := check.One(call.Args)
		if !ok {
			return
		}
		inner := sprintf.Calls(info, arg)
		if inner == nil || newError.Of(info, call.Fun) == "" {
			return
		}
		errorf := &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "fmt"}, Sel: &ast.Ident{Name: "Errorf"}}, Args: inner.Args}
		r.ReportHandwritten(call, "should use fmt.Errorf(...) instead of errors.New(fmt.Sprintf(...))",
			analysis.SuggestedFix{Message: "Use fmt.Errorf", TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(check.Render(pass.Fset, errorf))}}})
	})
	return nil, nil
}
