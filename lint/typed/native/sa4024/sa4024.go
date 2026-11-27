// Package sa4024 is staticcheck's SA4024: len or cap compared with being negative.
package sa4024

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports len(x) < 0, cap(x) < 0 and their mirrored forms.
var Analyzer = rule.Typed{
	Name:     "SA4024",
	Doc:      "Checking for impossible return value from a builtin function",
	URL:      "https://staticcheck.dev/docs/checks/#SA4024",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func zero(info *types.Info, e ast.Expr) bool {
	v, ok := check.IntegerLiteral(info, e)
	return ok && v.String() == "0"
}

func builtin(info *types.Info, e ast.Expr) (*ast.Ident, bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || id.Name != "len" && id.Name != "cap" {
		return nil, false
	}
	return id, check.Builtin(info, id, id.Name)
}

func run(pass *rule.Pass) error {
	info := pass.TypesInfo
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		var id *ast.Ident
		var ok bool
		switch bin.Op {
		case token.GTR:
			if zero(info, bin.X) {
				id, ok = builtin(info, bin.Y)
			}
		case token.LSS:
			if id, ok = builtin(info, bin.X); ok {
				ok = zero(info, bin.Y)
			}
		}
		if ok {
			r.Report(bin, fmt.Sprintf("builtin function %s does not return negative values", id.Name))
		}
	})
	return nil
}
