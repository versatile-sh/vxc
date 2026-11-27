// Package sa4026 is staticcheck's SA4026: a negated zero written as a floating-point constant, which is positive zero.
package sa4026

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

// Analyzer reports -0.0, -float64(0) and float64(-0) in their float32 and float64 forms, with the math.Copysign fix.
var Analyzer = rule.Typed{
	Name:     "SA4026",
	Doc:      "Go constants cannot express negative zero",
	URL:      "https://staticcheck.dev/docs/checks/#SA4026",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

const (
	copysign = "math.Copysign(0, -1)"
	fix      = "Use math.Copysign to create negative zero"
	plain    = "in Go, the floating-point literal '-0.0' is the same as '0.0', it does not produce a negative zero"
)

var floats = map[string]bool{"float32": true, "float64": true}

func literal(e ast.Expr, kind token.Token, value string) *ast.BasicLit {
	lit, ok := ast.Unparen(e).(*ast.BasicLit)
	if !ok || lit.Kind != kind || lit.Value != value {
		return nil
	}
	return lit
}

func conversion(e ast.Expr) (*ast.Ident, ast.Expr) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, nil
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || !floats[id.Name] {
		return nil, nil
	}
	return id, call.Args[0]
}

func negative(e ast.Expr) ast.Expr {
	if neg, ok := ast.Unparen(e).(*ast.UnaryExpr); ok && neg.Op == token.SUB {
		return neg.X
	}
	return nil
}

func match(n ast.Node) (conv *ast.Ident, lit *ast.BasicLit, ok bool) {
	switch x := n.(type) {
	case *ast.UnaryExpr:
		if x.Op != token.SUB {
			return nil, nil, false
		}
		if literal(x.X, token.FLOAT, "0.0") != nil {
			return nil, nil, true
		}
		if id, arg := conversion(x.X); id != nil {
			if lit = literal(arg, token.INT, "0"); lit == nil {
				lit = literal(arg, token.FLOAT, "0.0")
			}
			return id, lit, lit != nil
		}
	case *ast.CallExpr:
		if id, arg := conversion(x); id != nil {
			if inner := negative(arg); inner != nil {
				lit = literal(inner, token.INT, "0")
				return id, lit, lit != nil
			}
		}
	}
	return nil, nil, false
}

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.UnaryExpr)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		id, lit, ok := match(n)
		if !ok {
			return
		}
		message, replacement := plain, copysign
		if id != nil {
			if conv, ok := pass.TypesInfo.ObjectOf(id).(*types.TypeName); ok {
				message = fmt.Sprintf("in Go, the floating-point expression '%s' is the same as '%s(%s)', it does not produce a negative zero",
					check.Render(pass.Fset, n), conv.Name(), check.Render(pass.Fset, lit))
				if conv.Name() == "float32" {
					replacement = "float32(" + copysign + ")"
				}
			}
		}
		r.Report(n, message, analysis.SuggestedFix{Message: fix, TextEdits: []analysis.TextEdit{{Pos: n.Pos(), End: n.End(), NewText: []byte(replacement)}}})
	})
	return nil
}
