// Package sa6005 is staticcheck's SA6005: strings.ToLower(a) == strings.ToLower(b) where strings.EqualFold(a, b) says
// the same.
package sa6005

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a comparison of two strings.ToLower or two strings.ToUpper calls, with the fix that calls
// strings.EqualFold.
var Analyzer = &analysis.Analyzer{
	Name:     "SA6005",
	Doc:      "Inefficient string comparison with strings.ToLower or strings.ToUpper",
	URL:      "https://staticcheck.dev/docs/checks/#SA6005",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var fold = check.NewSymbols("strings.ToLower", "strings.ToUpper")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "strings")) || !check.Visible(pass, "strings") {
		return nil, nil
	}
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL && bin.Op != token.NEQ {
			return
		}
		x, ok := ast.Unparen(bin.X).(*ast.CallExpr)
		if !ok || len(x.Args) != 1 {
			return
		}
		y, ok := ast.Unparen(bin.Y).(*ast.CallExpr)
		if !ok || len(y.Args) != 1 || fold.Of(info, x.Fun) == "" {
			return
		}
		if !check.Recalls(info, check.Func(info, x.Fun), y.Fun) {
			return
		}
		var replacement ast.Expr = &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: &ast.Ident{Name: "strings"}, Sel: &ast.Ident{Name: "EqualFold"}},
			Args: []ast.Expr{ast.Unparen(x.Args[0]), ast.Unparen(y.Args[0])},
		}
		method := "strings.EqualFold"
		if bin.Op == token.NEQ {
			replacement = &ast.UnaryExpr{Op: token.NOT, X: replacement}
			method = "!" + method
		}
		pass.Report(analysis.Diagnostic{
			Pos: bin.Pos(), End: bin.End(),
			Message: fmt.Sprintf("should use %s instead", method),
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "replace with " + method,
				TextEdits: []analysis.TextEdit{{Pos: bin.Pos(), End: bin.End(), NewText: []byte(check.Render(pass.Fset, replacement))}},
			}},
		})
	})
	return nil, nil
}
