// Package sa1004 is staticcheck's SA1004: time.Sleep of a small untyped integer, which sleeps nanoseconds.
package sa1004

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports time.Sleep(n) for an integer literal n other than 0 and up to 120, with fixes that multiply it by
// time.Nanosecond or time.Second.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1004",
	Doc:      "Suspiciously small untyped constant in 'time.Sleep'",
	URL:      "https://staticcheck.dev/docs/checks/#SA1004",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var sleep = check.NewSymbols("time.Sleep")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "time")) || !check.Visible(pass, "time") {
		return nil, nil
	}
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		lit, ok := check.One(call.Args)
		if !ok {
			return
		}
		value, ok := check.IntegerLiteral(info, lit)
		if !ok || sleep.Of(info, call.Fun) == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		v, ok := constant.Int64Val(value)
		if !ok || v == 0 || v > 120 {
			return
		}
		times := func(unit string) []byte {
			return []byte(check.Render(pass.Fset, &ast.BinaryExpr{X: lit, Op: token.MUL, Y: &ast.SelectorExpr{X: &ast.Ident{Name: "time"}, Sel: &ast.Ident{Name: unit}}}))
		}
		pass.Report(analysis.Diagnostic{
			Pos: lit.Pos(), End: lit.End(),
			Message: fmt.Sprintf("sleeping for %d nanoseconds is probably a bug; be explicit if it isn't", v),
			SuggestedFixes: []analysis.SuggestedFix{
				{Message: "Explicitly use nanoseconds", TextEdits: []analysis.TextEdit{{Pos: lit.Pos(), End: lit.End(), NewText: times("Nanosecond")}}},
				{Message: "Use seconds", TextEdits: []analysis.TextEdit{{Pos: lit.Pos(), End: lit.End(), NewText: times("Second")}}},
			},
		})
	})
	return nil, nil
}
