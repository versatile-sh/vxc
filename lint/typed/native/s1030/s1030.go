// Package s1030 is staticcheck's S1030: a bytes.Buffer converted through the wrong one of String and Bytes.
package s1030

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports string(buf.Bytes()) and []byte(buf.String()), with the fix that calls the other method.
var Analyzer = &analysis.Analyzer{
	Name:     "S1030",
	Doc:      "Use bytes.Buffer.String or bytes.Buffer.Bytes",
	URL:      "https://staticcheck.dev/docs/checks/#S1030",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var accessors = check.NewSymbols("(*bytes.Buffer).Bytes", "(*bytes.Buffer).String")

func other(method string) string {
	if method == "(*bytes.Buffer).Bytes" {
		return "String"
	}
	return "Bytes"
}

func converts(info *types.Info, fun ast.Expr) string {
	t := types.Unalias(info.TypeOf(fun))
	if t == types.Universe.Lookup("string").Type() {
		return "(*bytes.Buffer).Bytes"
	}
	if s, ok := t.(*types.Slice); ok && types.Unalias(s.Elem()) == types.Universe.Lookup("byte").Type() {
		return "(*bytes.Buffer).String"
	}
	return ""
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Path() == "bytes" || pass.Pkg.Path() == "bytes_test" {
		return nil, nil
	}
	r := check.NewReporter(pass)
	for c := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Root().Preorder((*ast.CallExpr)(nil)) {
		call := c.Node().(*ast.CallExpr)
		if len(call.Args) != 1 {
			continue
		}
		inner, ok := call.Args[0].(*ast.CallExpr)
		if !ok || len(inner.Args) != 0 {
			continue
		}
		sel, ok := ast.Unparen(inner.Fun).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		method := accessors.Of(pass.TypesInfo, inner.Fun)
		if method == "" || converts(pass.TypesInfo, call.Fun) != method {
			continue
		}
		if _, indexed := c.Parent().Node().(*ast.IndexExpr); indexed && other(method) == "String" {
			continue
		}
		better := &ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.Unparen(sel.X), Sel: &ast.Ident{Name: other(method)}}}
		r.ReportHandwritten(call, fmt.Sprintf("should use %v.%s() instead of %v", check.Render(pass.Fset, sel.X), other(method), check.Render(pass.Fset, call)),
			analysis.SuggestedFix{Message: "Simplify conversion", TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(check.Render(pass.Fset, better))}}})
	}
	return nil, nil
}
