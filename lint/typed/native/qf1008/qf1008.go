// Package qf1008 is staticcheck's QF1008: an embedded field named in a selector that reaches the same field without it.
package qf1008

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports each embedded field a selector can omit, with the fix that removes it.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1008",
	Doc:      "Omit embedded fields from selector expression",
	URL:      "https://staticcheck.dev/docs/checks/#QF1008",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

type chain struct {
	x      ast.Expr
	fields []*ast.Ident
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	var rootPos, rootEnd token.Pos
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		expr := n.(*ast.SelectorExpr)
		nested := rootPos <= expr.Pos() && expr.End() <= rootEnd
		if !nested {
			rootPos, rootEnd = expr.Pos(), expr.End()
		}
		if _, ok := expr.X.(*ast.SelectorExpr); !ok || nested {
			return
		}
		for _, c := range chains(expr) {
			omit(pass, r, c)
		}
	})
	return nil, nil
}

func chains(e ast.Expr) []chain {
	var out []chain
	selecting := false
	for e != nil {
		sel, ok := e.(*ast.SelectorExpr)
		if ok && !selecting {
			out = append(out, chain{})
		}
		if ok {
			c := &out[len(out)-1]
			c.x, c.fields = sel.X, append(c.fields, sel.Sel)
		}
		selecting, e = ok, leftmost(e)
	}
	for _, c := range out {
		slices.Reverse(c.fields)
	}
	slices.Reverse(out)
	return out
}

func leftmost(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.SelectorExpr:
		return x.X
	case *ast.CallExpr:
		return x.Fun
	case *ast.IndexExpr:
		return x.X
	case *ast.IndexListExpr:
		return x.X
	case *ast.SliceExpr:
		return x.X
	case *ast.TypeAssertExpr:
		return x.X
	case *ast.CompositeLit:
		return x.Type
	}
	return nil
}

func embedded(info *types.Info, id *ast.Ident) bool {
	v, ok := info.ObjectOf(id).(*types.Var)
	return ok && v.Embedded()
}

func omit(pass *analysis.Pass, r *check.Reporter, c chain) {
	for base, fields := pass.TypesInfo.TypeOf(c.x), c.fields; len(fields) >= 2; base, fields = pass.TypesInfo.ObjectOf(fields[0]).Type(), fields[1:] {
		hop, next := fields[0], fields[1]
		if base == types.Typ[types.Invalid] || check.Rejects(!embedded(pass.TypesInfo, hop)) {
			continue
		}
		left, leftLeg, _ := types.LookupFieldOrMethod(base, true, pass.Pkg, hop.Name)
		if !left.(*types.Var).Embedded() {
			continue
		}
		direct, directPath, _ := types.LookupFieldOrMethod(base, true, pass.Pkg, next.Name)
		if direct != pass.TypesInfo.ObjectOf(next) {
			continue
		}
		_, rightLeg, _ := types.LookupFieldOrMethod(left.Type(), true, pass.Pkg, next.Name)
		if !slices.Equal(directPath, slices.Concat(leftLeg, rightLeg)) {
			continue
		}
		r.Report(hop, fmt.Sprintf("could remove embedded field %q from selector", hop.Name), analysis.SuggestedFix{
			Message:   fmt.Sprintf("Remove embedded field %q from selector", hop.Name),
			TextEdits: []analysis.TextEdit{{Pos: hop.Pos(), End: next.Pos()}},
		})
	}
}
