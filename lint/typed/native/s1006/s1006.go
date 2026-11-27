// Package s1006 is staticcheck's S1006: a for loop whose condition is the constant true.
package s1006

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports for true { ... } without init or post statement, the condition being an identifier of an untyped or
// bool constant whose value is true, outside generated files.
var Analyzer = rule.Typed{
	Name:     "S1006",
	Doc:      `Use "for { ... }" for infinite loops`,
	URL:      "https://staticcheck.dev/docs/checks/#S1006",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.ForStmt)
		if loop.Init != nil || loop.Post != nil {
			return
		}
		id, ok := loop.Cond.(*ast.Ident)
		if !ok {
			return
		}
		c, ok := pass.TypesInfo.ObjectOf(id).(*types.Const)
		if !ok {
			return
		}
		basic, ok := c.Type().(*types.Basic)
		if !ok || basic.Kind() != types.UntypedBool && basic.Kind() != types.Bool || !constant.BoolVal(c.Val()) {
			return
		}
		if r.Generated(loop.Pos()) {
			return
		}
		pass.Report(rule.Diagnostic{Pos: loop.For, End: loop.Cond.End(), Message: "should use for {} instead of for true {}"})
	})
	return nil
}
