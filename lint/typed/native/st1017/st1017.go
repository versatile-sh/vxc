// Package st1017 is staticcheck's ST1017: a Yoda condition, a constant compared with a variable.
package st1017

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a comparison with == or != whose left operand is a constant expression without identifiers and whose
// right operand is not, outside generated files, with the fix that swaps them.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1017",
	Doc:      "Don't use Yoda conditions",
	URL:      "https://staticcheck.dev/docs/checks/#ST1017",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func trulyConstant(info *types.Info, e ast.Expr) bool {
	if tv, ok := info.Types[e]; !ok || tv.Value == nil {
		return false
	}
	truly := true
	ast.Inspect(e, func(n ast.Node) bool {
		if _, ok := n.(*ast.Ident); ok {
			truly = false
			return false
		}
		return true
	})
	return truly
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL && bin.Op != token.NEQ {
			return
		}
		left, right := ast.Unparen(bin.X), ast.Unparen(bin.Y)
		if !trulyConstant(info, left) || trulyConstant(info, right) {
			return
		}
		swapped := &ast.BinaryExpr{X: right, Op: bin.Op, Y: left}
		r.ReportHandwritten(bin, "don't use Yoda conditions",
			analysis.SuggestedFix{Message: "Un-Yoda-fy", TextEdits: []analysis.TextEdit{{Pos: bin.Pos(), End: bin.End(), NewText: []byte(check.Render(pass.Fset, swapped))}}})
	})
	return nil, nil
}
