// Package st1015 is staticcheck's ST1015: a switch whose default case is neither the first nor the last.
package st1015

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the default case of an expression switch, outside generated files, when it sits between other
// cases and neither it nor the case before it ends in fallthrough.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1015",
	Doc:      "A switch's default case should be the first or last case",
	URL:      "https://staticcheck.dev/docs/checks/#ST1015",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func hasFallthrough(clause ast.Stmt) bool {
	body := clause.(*ast.CaseClause).Body
	for i := len(body) - 1; i >= 0; i-- {
		switch stmt := body[i].(type) {
		case *ast.EmptyStmt:
		case *ast.BranchStmt:
			return stmt.Tok == token.FALLTHROUGH
		default:
			return false
		}
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.SwitchStmt)(nil)}, func(n ast.Node) {
		list := n.(*ast.SwitchStmt).Body.List
		defaultIdx := -1
		for i, c := range list {
			if c.(*ast.CaseClause).List == nil {
				defaultIdx = i
				break
			}
		}
		if defaultIdx <= 0 || defaultIdx == len(list)-1 {
			return
		}
		if hasFallthrough(list[defaultIdx-1]) || hasFallthrough(list[defaultIdx]) {
			return
		}
		r.ReportHandwritten(list[defaultIdx], "default case should be first or last in switch statement")
	})
	return nil, nil
}
