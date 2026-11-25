// Package qf1006 is staticcheck's QF1006: a for loop without a condition that begins with if cond { break }.
package qf1006

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the if statement that begins a for loop without init, condition or post statement when its only
// statement is an unlabelled break and it has no else, with the fix that makes its negated condition the loop's.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1006",
	Doc:      "Lift if+break into loop condition",
	URL:      "https://staticcheck.dev/docs/checks/#QF1006",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func lifted(loop *ast.ForStmt) *ast.IfStmt {
	if loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) == 0 {
		return nil
	}
	ifs, ok := check.Inner(loop.Body.List[0]).(*ast.IfStmt)
	if !ok || ifs.Init != nil || !check.Absent(ifs.Else) {
		return nil
	}
	if len(ifs.Body.List) != 1 {
		return nil
	}
	branch, ok := check.Inner(ifs.Body.List[0]).(*ast.BranchStmt)
	if !ok || branch.Tok != token.BREAK || branch.Label != nil {
		return nil
	}
	return ifs
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.ForStmt)
		ifs := lifted(loop)
		if ifs == nil {
			return
		}
		pos := loop.Pos() + token.Pos(len("for"))
		cond := check.NegateDeMorgan(ast.Unparen(ifs.Cond), false)
		r.Report(ifs, "could lift into loop condition",
			analysis.SuggestedFix{Message: "Lift into loop condition", TextEdits: []analysis.TextEdit{
				{Pos: pos, End: pos, NewText: []byte(" " + check.Render(pass.Fset, cond))},
				{Pos: ifs.Pos(), End: ifs.End()},
			}})
	})
	return nil, nil
}
