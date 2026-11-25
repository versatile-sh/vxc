// Package s1004 is staticcheck's S1004: bytes.Compare(a, b) == 0, which bytes.Equal says directly.
package s1004

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports bytes.Compare(a, b) compared with == or != against 0, outside generated files and outside the bytes
// package, with the fix that calls bytes.Equal.
var Analyzer = &analysis.Analyzer{
	Name:     "S1004",
	Doc:      "Replace call to bytes.Compare with bytes.Equal",
	URL:      "https://staticcheck.dev/docs/checks/#S1004",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var compare = check.NewSymbols("bytes.Compare")

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Path() == "bytes" || pass.Pkg.Path() == "bytes_test" {
		return nil, nil
	}
	if check.Rejects(!check.Imports(pass.Pkg, "bytes")) || !check.Visible(pass, "bytes") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL && bin.Op != token.NEQ {
			return
		}
		call := compare.Calls(info, bin.X)
		if call == nil {
			return
		}
		if v, ok := check.IntegerLiteral(info, bin.Y); !ok || v.String() != "0" {
			return
		}
		rendered := make([]string, len(call.Args))
		for i, arg := range call.Args {
			rendered[i] = check.Render(pass.Fset, arg)
		}
		var equal ast.Expr = &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "bytes"}, Sel: &ast.Ident{Name: "Equal"}}, Args: call.Args}
		prefix := ""
		if bin.Op == token.NEQ {
			prefix = "!"
			equal = &ast.UnaryExpr{Op: token.NOT, X: equal}
		}
		r.ReportHandwritten(bin, fmt.Sprintf("should use %sbytes.Equal(%s) instead", prefix, strings.Join(rendered, ", ")),
			analysis.SuggestedFix{Message: "Simplify use of bytes.Compare", TextEdits: []analysis.TextEdit{{Pos: bin.Pos(), End: bin.End(), NewText: []byte(check.Render(pass.Fset, equal))}}})
	})
	return nil, nil
}
