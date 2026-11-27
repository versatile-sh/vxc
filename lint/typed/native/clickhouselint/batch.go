package clickhouselint

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
)

type batchUsage struct {
	assignPos     token.Pos
	deferredClose bool
	returned      bool
}

func (b *batchUsage) report(name string, s sink) {
	if b.assignPos == token.NoPos || b.deferredClose || b.returned {
		return
	}
	s.reportf(b.assignPos, "clickhouse Batch %s must be closed defensively with defer %s.Close() after successful instantiation", name, name)
}

func checkBatches(pass *analysis.Pass, body *ast.BlockStmt) {
	s := sink{pass: pass, check: "chbatchclosecheck"}
	usages := map[string]*batchUsage{}
	ast.Inspect(body, func(n ast.Node) bool {
		if !skipNestedFuncLits(body, n) {
			return false
		}
		switch node := n.(type) {
		case *ast.AssignStmt:
			handleBatchAssign(pass, s, node, usages)
		case *ast.DeferStmt:
			handleBatchDefer(node, usages)
		case *ast.ReturnStmt:
			handleBatchReturn(node, usages)
		}
		return true
	})
	for name, u := range usages {
		u.report(name, s)
	}
}

func handleBatchAssign(pass *analysis.Pass, s sink, assign *ast.AssignStmt, usages map[string]*batchUsage) {
	for _, lhs := range assign.Lhs {
		name := identName(lhs)
		if name == "" {
			continue
		}
		if name == "_" && isChObj(pass, lhs, "Batch") {
			s.reportf(assign.Pos(), "clickhouse Batch assigned to blank identifier. Connection leak. clickhouse Batch must be instantiated and closed defensively with defer batch.Close() after successful instantiation")
			continue
		}
		if u, ok := usages[name]; ok {
			u.report(name, s)
			delete(usages, name)
		}
		if isChObj(pass, lhs, "Batch") {
			usages[name] = &batchUsage{assignPos: assign.Pos()}
		}
	}
}

func handleBatchDefer(deferStmt *ast.DeferStmt, usages map[string]*batchUsage) {
	switch fun := deferStmt.Call.Fun.(type) {
	case *ast.SelectorExpr:
		name := identName(fun.X)
		if u, ok := usages[name]; ok && name != "" && fun.Sel.Name == "Close" {
			u.deferredClose = true
		}
	case *ast.FuncLit:
		if fun.Type.Params != nil && len(fun.Type.Params.List) > 0 {
			return
		}
		markClosedInClosure(fun.Body, usages)
	}
}

func markClosedInClosure(body *ast.BlockStmt, usages map[string]*batchUsage) {
	ast.Inspect(body, func(n ast.Node) bool {
		if !skipNestedFuncLits(body, n) {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Close" {
			return true
		}
		if u, exists := usages[identName(sel.X)]; exists && identName(sel.X) != "" {
			u.deferredClose = true
		}
		return true
	})
}

func handleBatchReturn(ret *ast.ReturnStmt, usages map[string]*batchUsage) {
	for _, result := range ret.Results {
		if u, exists := usages[identName(result)]; exists && identName(result) != "" {
			u.returned = true
		}
	}
}
