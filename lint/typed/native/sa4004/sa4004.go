// Package sa4004 is staticcheck's SA4004: a loop whose body ends every iteration unconditionally.
package sa4004

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports the break or return that ends a for or range loop on its first iteration.
var Analyzer = rule.Typed{
	Name:     "SA4004",
	Doc:      "The loop exits unconditionally after one iteration",
	URL:      "https://staticcheck.dev/docs/checks/#SA4004",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func ranged(t types.Type) bool {
	terms := check.Terms(t)
	if len(terms) == 0 {
		return false
	}
	for _, u := range terms {
		switch u.(type) {
		case *types.Slice, *types.Chan, *types.Basic, *types.Pointer, *types.Array:
		case *types.Map, *types.Signature:
			return false
		default:
			panic(fmt.Sprintf("unhandled type %T", u))
		}
	}
	return true
}

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var body *ast.BlockStmt
		switch fn := n.(type) {
		case *ast.FuncDecl:
			body = fn.Body
		case *ast.FuncLit:
			body = fn.Body
		}
		if body != nil {
			function(pass.Analysis(), body)
		}
	})
	return nil
}

func function(pass *analysis.Pass, body *ast.BlockStmt) {
	var labels map[types.Object]ast.Stmt
	ast.Inspect(body, func(n ast.Node) bool {
		var loop ast.Node
		var inner *ast.BlockStmt
		switch n := n.(type) {
		case *ast.ForStmt:
			inner, loop = n.Body, n
		case *ast.RangeStmt:
			if !ranged(pass.TypesInfo.TypeOf(n.X)) {
				return true
			}
			inner, loop = n.Body, n
		default:
			return true
		}
		if len(inner.List) < 2 {
			return true
		}
		if labels == nil {
			labels = labelled(pass, body)
		}
		ours := func(label *ast.Ident) bool { return label == nil || labels[pass.TypesInfo.ObjectOf(label)] == loop }
		var exit ast.Node
		branching := false
		for _, stmt := range inner.List {
			switch stmt := stmt.(type) {
			case *ast.BranchStmt:
				switch stmt.Tok {
				case token.BREAK:
					if ours(stmt.Label) {
						exit = stmt
					}
				case token.CONTINUE:
					if ours(stmt.Label) {
						return false
					}
				}
			case *ast.ReturnStmt:
				exit = stmt
			case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.SelectStmt:
				branching = true
			}
		}
		if exit == nil || !branching {
			return false
		}
		ast.Inspect(inner, func(n ast.Node) bool {
			branch, ok := n.(*ast.BranchStmt)
			if !ok {
				return true
			}
			switch branch.Tok {
			case token.GOTO:
				exit = nil
				return false
			case token.CONTINUE:
				if branch.Label != nil && labels[pass.TypesInfo.ObjectOf(branch.Label)] != loop {
					return true
				}
				exit = nil
				return false
			}
			return true
		})
		if exit != nil {
			pass.Report(analysis.Diagnostic{Pos: exit.Pos(), End: exit.End(), Message: "the surrounding loop is unconditionally terminated"})
		}
		return true
	})
}

func labelled(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]ast.Stmt {
	labels := map[types.Object]ast.Stmt{}
	ast.Inspect(body, func(n ast.Node) bool {
		if label, ok := n.(*ast.LabeledStmt); ok {
			labels[pass.TypesInfo.ObjectOf(label.Label)] = label.Stmt
		}
		return true
	})
	return labels
}
