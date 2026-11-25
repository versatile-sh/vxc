// Package s1010 is staticcheck's S1010: s[a:len(s)], whose second index says what omitting it says.
package s1010

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the high index of a two-index slice of an identifier when it is the builtin len of that same
// object, outside generated files, with the fix that deletes it.
var Analyzer = &analysis.Analyzer{
	Name:     "S1010",
	Doc:      "Omit default slice index",
	URL:      "https://staticcheck.dev/docs/checks/#S1010",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.SliceExpr)(nil)}, func(n ast.Node) {
		expr := n.(*ast.SliceExpr)
		if expr.Max != nil {
			return
		}
		x, ok := ast.Unparen(expr.X).(*ast.Ident)
		if !ok {
			return
		}
		high, ok := ast.Unparen(expr.High).(*ast.CallExpr)
		if !ok {
			return
		}
		arg, ok := check.One(high.Args)
		if !ok || !check.Builtin(info, high.Fun, "len") || !check.Recalls(info, info.ObjectOf(x), arg) {
			return
		}
		r.ReportHandwritten(expr.High, "should omit second index in slice, s[a:len(s)] is identical to s[a:]",
			analysis.SuggestedFix{Message: "Simplify slice expression", TextEdits: []analysis.TextEdit{{Pos: expr.High.Pos(), End: expr.High.End()}}})
	})
	return nil, nil
}
