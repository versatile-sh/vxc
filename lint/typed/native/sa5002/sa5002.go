// Package sa5002 is staticcheck's SA5002: an empty for loop, which spins.
package sa5002

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a for loop with an empty body and no init or post statement: up to its condition (or its keyword)
// as spinning, and as a whole when it has a condition that cannot change, unless that condition is a false constant.
var Analyzer = rule.Typed{
	Name:     "SA5002",
	Doc:      `The empty for loop ("for {}") spins and can block the scheduler`,
	URL:      "https://staticcheck.dev/docs/checks/#SA5002",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.ForStmt)
		if len(loop.Body.List) != 0 || loop.Post != nil || loop.Init != nil {
			return
		}
		end := loop.For + token.Pos(len("for"))
		if loop.Cond != nil {
			if check.MayHaveSideEffects(loop.Cond) {
				return
			}
			if ident, ok := loop.Cond.(*ast.Ident); ok {
				if k, ok := pass.TypesInfo.ObjectOf(ident).(*types.Const); ok && !constant.BoolVal(k.Val()) {
					return
				}
			}
			pass.Report(rule.Diagnostic{Pos: loop.Pos(), End: loop.End(), Message: "loop condition never changes or has a race condition"})
			end = loop.Cond.End()
		}
		pass.Report(rule.Diagnostic{Pos: loop.For, End: end, Message: "this loop will spin, using 100% CPU"})
	})
	return nil
}
