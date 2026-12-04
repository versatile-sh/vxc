// Package sa4014 is staticcheck's SA4014: an if/else if chain that repeats a condition.
package sa4014

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports the second occurrence of a condition in an if/else if chain whose conditions have no side effects
// and whose ifs have no init statement.
var Analyzer = rule.Typed{
	Name:     "SA4014",
	Doc:      "An if/else if chain has repeated conditions and no side-effects; if the condition didn't match the first time, it won't match the second time, either",
	URL:      "https://staticcheck.dev/docs/checks/#SA4014",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	seen := map[*ast.IfStmt]bool{}
	var collect func(ifstmt *ast.IfStmt, conds []ast.Expr) ([]ast.Expr, bool)
	collect = func(ifstmt *ast.IfStmt, conds []ast.Expr) ([]ast.Expr, bool) {
		seen[ifstmt] = true
		if ifstmt.Init != nil || check.MayHaveSideEffects(ifstmt.Cond) {
			return nil, false
		}
		conds = append(conds, ifstmt.Cond)
		if next, ok := ifstmt.Else.(*ast.IfStmt); ok {
			return collect(next, conds)
		}
		return conds, true
	}
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		ifstmt := n.(*ast.IfStmt)
		if ifstmt.Else == nil || seen[ifstmt] {
			return
		}
		conds, ok := collect(ifstmt, nil)
		if !ok || len(conds) < 2 {
			return
		}
		counts := map[string]int{}
		for _, cond := range conds {
			s := check.Render(pass.Fset, cond)
			counts[s]++
			if counts[s] == 2 {
				pass.Report(rule.Diagnostic{Pos: cond.Pos(), End: cond.End(), Message: "this condition occurs multiple times in this if/else if chain"})
			}
		}
	})
	return nil
}
