// Package sa2001 is staticcheck's SA2001: an empty critical section, Lock directly followed by Unlock.
package sa2001

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x.Unlock() directly after x.Lock() and x.RUnlock() directly after x.RLock(), for methods and
// functions without parameters or results, outside the package sync_test.
var Analyzer = &analysis.Analyzer{
	Name:     "SA2001",
	Doc:      "Empty critical section, did you mean to defer the unlock?",
	URL:      "https://staticcheck.dev/docs/checks/#SA2001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func locking(name string) bool {
	switch name {
	case "Lock", "Unlock", "RLock", "RUnlock":
		return true
	}
	return false
}

func mutex(info *types.Info, s ast.Stmt) (ast.Expr, string, bool) {
	expr, ok := s.(*ast.ExprStmt)
	if !ok {
		return nil, "", false
	}
	call, ok := ast.Unparen(expr.X).(*ast.CallExpr)
	if !ok {
		return nil, "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || check.Rejects(!locking(sel.Sel.Name)) {
		return nil, "", false
	}
	fn, ok := info.ObjectOf(sel.Sel).(*types.Func)
	if !ok {
		return nil, "", false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return nil, "", false
	}
	return sel.X, fn.Name(), true
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Path() == "sync_test" {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BlockStmt)(nil)}, func(n ast.Node) {
		block := n.(*ast.BlockStmt)
		if len(block.List) < 2 {
			return
		}
		for i := range block.List[:len(block.List)-1] {
			x1, method1, ok1 := mutex(info, block.List[i])
			x2, method2, ok2 := mutex(info, block.List[i+1])
			if !ok1 || !ok2 {
				continue
			}
			pair := method1 == "Lock" && method2 == "Unlock" || method1 == "RLock" && method2 == "RUnlock"
			if pair && check.Render(pass.Fset, x1) == check.Render(pass.Fset, x2) {
				r.Report(block.List[i+1], "empty critical section")
			}
		}
	})
	return nil, nil
}
