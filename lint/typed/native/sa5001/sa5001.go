// Package sa5001 is staticcheck's SA5001: deferring Close on a value before checking the error that came with it.
package sa5001

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x, err := f() followed directly by defer x.Close() when f's last result is an error.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5001",
	Doc:      "Deferring Close before checking for a possible error",
	URL:      "https://staticcheck.dev/docs/checks/#SA5001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func selectorX(sel *ast.SelectorExpr) ast.Node {
	switch x := sel.X.(type) {
	case *ast.SelectorExpr:
		return selectorX(x)
	default:
		return x
	}
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BlockStmt)(nil)}, func(node ast.Node) {
		block := node.(*ast.BlockStmt)
		if len(block.List) < 2 {
			return
		}
		for i, stmt := range block.List[:len(block.List)-1] {
			if _, ok := block.List[i+1].(*ast.DeferStmt); check.Rejects(!ok) {
				continue
			}
			assign, ok := stmt.(*ast.AssignStmt)
			if !ok || len(assign.Rhs) != 1 || len(assign.Lhs) < 2 {
				continue
			}
			if lhs, ok := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident); ok && lhs.Name == "_" {
				continue
			}
			call, ok := assign.Rhs[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			sig, ok := info.TypeOf(call.Fun).(*types.Signature)
			if !ok || sig.Results().Len() < 2 {
				continue
			}
			if last := sig.Results().At(sig.Results().Len() - 1); last.Type().String() != "error" {
				continue
			}
			lhs, ok := assign.Lhs[0].(*ast.Ident)
			if !ok {
				continue
			}
			def, ok := block.List[i+1].(*ast.DeferStmt)
			if !ok {
				continue
			}
			sel, ok := def.Call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			ident, ok := selectorX(sel).(*ast.Ident)
			if !ok || info.ObjectOf(ident) != info.ObjectOf(lhs) || sel.Sel.Name != "Close" {
				continue
			}
			r.Report(def, fmt.Sprintf("should check error returned from %s() before deferring %s", check.Render(pass.Fset, call.Fun), check.Render(pass.Fset, def.Call)))
		}
	})
	return nil, nil
}
