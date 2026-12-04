// Package sa9010 is staticcheck's SA9010: a deferred call whose result is a function that is never called.
package sa9010

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a defer statement whose call returns a single value of function type.
var Analyzer = rule.Typed{
	Name:     "SA9010",
	Doc:      "Returned function should be called in defer",
	URL:      "https://staticcheck.dev/docs/checks/#SA9010",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.DeferStmt)(nil)}, func(n ast.Node) {
		def := n.(*ast.DeferStmt)
		if _, ok := pass.TypesInfo.TypeOf(def.Call).Underlying().(*types.Signature); ok {
			pass.Report(rule.Diagnostic{Pos: def.Pos(), End: def.End(), Message: "deferred return function not called"})
		}
	})
	return nil
}
