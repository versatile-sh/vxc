// Package s1023 is staticcheck's S1023: a break that ends a case clause, or a return that ends a function without
// results.
package s1023

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports an unlabelled break as the last of two or more statements of a case clause, and a return as the
// last statement of a function or function literal without results, outside generated files.
var Analyzer = rule.Typed{
	Name:     "S1023",
	Doc:      "Omit redundant control flow",
	URL:      "https://staticcheck.dev/docs/checks/#S1023",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func last(ret *ast.FieldList, body *ast.BlockStmt) *ast.ReturnStmt {
	if ret != nil || body == nil || len(body.List) < 1 {
		return nil
	}
	rst, _ := body.List[len(body.List)-1].(*ast.ReturnStmt)
	return rst
}

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	nodes := []ast.Node{(*ast.CaseClause)(nil), (*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder(nodes, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CaseClause:
			if len(n.Body) < 2 {
				return
			}
			branch, ok := n.Body[len(n.Body)-1].(*ast.BranchStmt)
			if !ok || branch.Tok != token.BREAK || branch.Label != nil {
				return
			}
			r.ReportHandwritten(branch, "redundant break statement")
		case *ast.FuncDecl:
			if rst := last(n.Type.Results, n.Body); rst != nil {
				r.ReportHandwritten(rst, "redundant return statement")
			}
		case *ast.FuncLit:
			if rst := last(n.Type.Results, n.Body); rst != nil {
				r.ReportHandwritten(rst, "redundant return statement")
			}
		}
	})
	return nil
}
