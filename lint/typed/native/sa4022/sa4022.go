// Package sa4022 is staticcheck's SA4022: comparing the address of a variable against nil.
package sa4022

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports &x == nil and &x != nil.
var Analyzer = rule.Typed{
	Name:     "SA4022",
	Doc:      "Comparing the address of a variable against nil",
	URL:      "https://staticcheck.dev/docs/checks/#SA4022",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL && bin.Op != token.NEQ {
			return
		}
		if addr, ok := ast.Unparen(bin.X).(*ast.UnaryExpr); !ok || addr.Op != token.AND {
			return
		}
		if check.Builtin(pass.TypesInfo, bin.Y, "nil") {
			r.Report(bin, "the address of a variable cannot be nil")
		}
	})
	return nil
}
