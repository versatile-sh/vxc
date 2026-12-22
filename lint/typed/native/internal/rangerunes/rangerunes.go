// Package rangerunes holds the rule shared by S1029 and SA6003: a range over []rune(s) of a string s, which ranges over s.
package rangerunes

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/ast/astutil"
	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
)

// Run reports each range statement with a blank key over a []rune conversion of a string that is used only by that
// range, the conversion written in place or held by a local variable defined once, under message.
func Run(pass *analysis.Pass, message string) (any, error) {
	for _, f := range pass.Files {
		if !candidate(f) {
			continue
		}
		uses := map[types.Object]int{}
		defs := map[types.Object]ast.Expr{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if obj := pass.TypesInfo.ObjectOf(n); obj != nil {
					uses[obj]++
				}
			case *ast.AssignStmt:
				if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
					if id, ok := n.Lhs[0].(*ast.Ident); ok {
						if obj := pass.TypesInfo.Defs[id]; obj != nil {
							defs[obj] = n.Rhs[0]
						}
					}
				}
			case *ast.ValueSpec:
				if len(n.Names) == 1 && len(n.Values) == 1 {
					if obj := pass.TypesInfo.Defs[n.Names[0]]; obj != nil {
						defs[obj] = n.Values[0]
					}
				}
			}
			return true
		})
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					ast.Inspect(n, func(m ast.Node) bool { return visit(pass, m, message, uses, defs) })
				}
			case *ast.FuncLit:
				ast.Inspect(n, func(m ast.Node) bool { return visit(pass, m, message, uses, defs) })
			}
			return true
		})
	}
	return nil, nil
}

func candidate(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if rng, ok := n.(*ast.RangeStmt); ok && !found && astutil.IsBlank(rng.Key) {
			switch ast.Unparen(rng.X).(type) {
			case *ast.Ident, *ast.CallExpr:
				found = true
			}
		}
		return !found
	})
	return found
}

func visit(pass *analysis.Pass, n ast.Node, message string, uses map[types.Object]int, defs map[types.Object]ast.Expr) bool {
	rng, ok := n.(*ast.RangeStmt)
	if !ok || !astutil.IsBlank(rng.Key) {
		return true
	}
	x := ast.Unparen(rng.X)
	if id, ok := x.(*ast.Ident); ok {
		obj := pass.TypesInfo.ObjectOf(id)
		v, isVar := obj.(*types.Var)
		if !isVar || v.IsField() || uses[obj] != 2 {
			return true
		}
		rhs, ok := defs[obj]
		if !ok {
			return true
		}
		x = ast.Unparen(rhs)
	}
	call, ok := x.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !pass.TypesInfo.Types[call.Fun].IsType() {
		return true
	}
	src, ok := typeutil.CoreType(pass.TypesInfo.TypeOf(call.Args[0])).(*types.Basic)
	if !ok || src.Kind() != types.String {
		return true
	}
	dst, ok := typeutil.CoreType(pass.TypesInfo.TypeOf(call)).(*types.Slice)
	if !ok {
		return true
	}
	elem, ok := types.Unalias(dst.Elem()).(*types.Basic)
	if !ok || elem.Kind() != types.Int32 {
		return true
	}
	pass.Report(analysis.Diagnostic{Pos: rng.Pos(), Message: message})
	return true
}
