// Package sa4016 is staticcheck's SA4016: a bitwise and, or or xor with 0, which does nothing useful.
package sa4016

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports x & 0, x | 0 and x ^ 0 on integers, the 0 written as a literal or as a constant of this package
// declared alone as iota.
var Analyzer = rule.Typed{
	Name:     "SA4016",
	Doc:      "Certain bitwise operations, such as x ^ 0, do not do anything useful",
	URL:      "https://staticcheck.dev/docs/checks/#SA4016",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func isIota(obj types.Object) bool {
	if obj.Name() != "iota" {
		return false
	}
	c, ok := obj.(*types.Const)
	return ok && c.Pkg() == nil
}

func integers(t types.Type) bool {
	terms := check.Terms(t)
	if len(terms) == 0 {
		return false
	}
	for _, term := range terms {
		b, ok := term.(*types.Basic)
		if !ok || b.Info()&types.IsInteger == 0 {
			return false
		}
	}
	return true
}

func run(pass *rule.Pass) error {
	info := pass.TypesInfo
	r := check.NewReporter(pass.Analysis())
	render := func(n ast.Node) string { return check.Render(pass.Fset, n) }
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(node ast.Node) {
		binop := node.(*ast.BinaryExpr)
		switch binop.Op {
		case token.AND, token.OR, token.XOR:
		default:
			return
		}
		y, isIdent := binop.Y.(*ast.Ident)
		zero, isLiteral := check.IntegerLiteral(info, binop.Y)
		if check.Rejects(!isIdent && !isLiteral) {
			return
		}
		if !integers(info.TypeOf(binop)) {
			return
		}
		if isIdent {
			obj, ok := info.ObjectOf(y).(*types.Const)
			if !ok || obj.Pkg() != pass.Pkg {
				return
			}
			if v, _ := constant.Int64Val(obj.Val()); v != 0 {
				return
			}
			path, _ := astutil.PathEnclosingInterval(check.File(pass.Analysis(), obj.Pos()), obj.Pos(), obj.Pos())
			if len(path) < 2 {
				return
			}
			spec, ok := path[1].(*ast.ValueSpec)
			if !ok || len(spec.Names) != 1 || len(spec.Values) != 1 {
				return
			}
			ident, ok := spec.Values[0].(*ast.Ident)
			if !ok || !isIota(info.ObjectOf(ident)) {
				return
			}
			switch binop.Op {
			case token.AND:
				r.Report(binop, fmt.Sprintf("%s always equals 0; %s is defined as iota and has value 0, maybe %s is meant to be 1 << iota?", render(binop), render(binop.Y), render(binop.Y)))
			case token.OR, token.XOR:
				r.Report(binop, fmt.Sprintf("%s always equals %s; %s is defined as iota and has value 0, maybe %s is meant to be 1 << iota?", render(binop), render(binop.X), render(binop.Y), render(binop.Y)))
			}
		} else if isLiteral && constant.Compare(zero, token.EQL, constant.MakeInt64(0)) {
			switch binop.Op {
			case token.AND:
				r.Report(binop, fmt.Sprintf("%s always equals 0", render(binop)))
			case token.OR, token.XOR:
				r.Report(binop, fmt.Sprintf("%s always equals %s", render(binop), render(binop.X)))
			}
		}
	})
	return nil
}
