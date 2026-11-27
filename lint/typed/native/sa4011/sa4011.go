// Package sa4011 is staticcheck's SA4011: a break at the end of a case of a switch or select inside a loop.
package sa4011

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports an unlabelled break that ends a case of a switch or select statement placed directly in the body of
// a for or range loop, or that ends either branch of an if statement ending such a case.
var Analyzer = rule.Typed{
	Name:     "SA4011",
	Doc:      "Break statement with no effect. Did you mean to break out of an outer loop?",
	URL:      "https://staticcheck.dev/docs/checks/#SA4011",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func clauses(stmt ast.Stmt) [][]ast.Stmt {
	var blocks [][]ast.Stmt
	switch stmt := stmt.(type) {
	case *ast.SwitchStmt:
		for _, c := range stmt.Body.List {
			blocks = append(blocks, c.(*ast.CaseClause).Body)
		}
	case *ast.SelectStmt:
		for _, c := range stmt.Body.List {
			blocks = append(blocks, c.(*ast.CommClause).Body)
		}
	}
	return blocks
}

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil), (*ast.RangeStmt)(nil)}, func(n ast.Node) {
		var body *ast.BlockStmt
		switch n := n.(type) {
		case *ast.ForStmt:
			body = n.Body
		case *ast.RangeStmt:
			body = n.Body
		}
		for _, stmt := range body.List {
			for _, list := range clauses(stmt) {
				if len(list) == 0 {
					continue
				}
				lasts := []ast.Stmt{list[len(list)-1]}
				if ifs, ok := lasts[0].(*ast.IfStmt); ok {
					if len(ifs.Body.List) == 0 {
						continue
					}
					lasts[0] = ifs.Body.List[len(ifs.Body.List)-1]
					if block, ok := ifs.Else.(*ast.BlockStmt); ok && len(block.List) != 0 {
						lasts = append(lasts, block.List[len(block.List)-1])
					}
				}
				for _, last := range lasts {
					if branch, ok := last.(*ast.BranchStmt); ok && branch.Tok == token.BREAK && branch.Label == nil {
						r.Report(branch, "ineffective break statement. Did you mean to break out of the outer loop?")
					}
				}
			}
		}
	})
	return nil
}
