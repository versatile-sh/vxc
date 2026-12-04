package clickhouselint

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
)

func checkRows(pass *analysis.Pass, body *ast.BlockStmt) {
	s := sink{pass: pass, check: "chrowserrcheck"}
	pending := map[string]token.Pos{}
	ast.Inspect(body, func(n ast.Node) bool {
		if !skipNestedFuncLits(body, n) {
			return false
		}
		if assign, ok := n.(*ast.AssignStmt); ok {
			for _, lhs := range assign.Lhs {
				name := identName(lhs)
				if name == "" {
					continue
				}
				if pos, ok := pending[name]; ok {
					reportRowsErr(s, pos, name)
				}
				delete(pending, name)
			}
			return true
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		name := identName(sel.X)
		if name == "" || !isChObj(pass, sel.X, "Rows") {
			return true
		}
		switch sel.Sel.Name {
		case "Next":
			if _, exists := pending[name]; !exists {
				pending[name] = call.Pos()
			}
		case "Err":
			delete(pending, name)
		}
		return true
	})
	for name, pos := range pending {
		reportRowsErr(s, pos, name)
	}
}

func reportRowsErr(s sink, pos token.Pos, name string) {
	s.reportf(pos, "clickhouse %s.Err() must be checked after %s.Next()", name, name)
}
