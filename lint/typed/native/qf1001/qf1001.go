// Package qf1001 is staticcheck's QF1001: a negated comparison or logical expression that De Morgan's law can rewrite.
package qf1001

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports !(a op b) with no float operand, with fixes that push the negation in, once, recursively and with
// parentheses simplified.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1001",
	Doc:      "Apply De Morgan's law",
	URL:      "https://staticcheck.dev/docs/checks/#QF1001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	hasFloats := func(expr ast.Expr) bool {
		found := false
		ast.Inspect(expr, func(node ast.Node) bool {
			if expr, ok := node.(ast.Expr); ok {
				if typ := info.TypeOf(expr); typ != nil {
					if basic, ok := typ.Underlying().(*types.Basic); ok && basic.Info()&types.IsFloat != 0 {
						found = true
						return false
					}
				}
			}
			return true
		})
		return found
	}
	render := func(n ast.Node) string { return check.Render(pass.Fset, n) }
	parenthesized := map[ast.Expr]bool{}
	nodes := []ast.Node{(*ast.UnaryExpr)(nil), (*ast.BinaryExpr)(nil), (*ast.IfStmt)(nil), (*ast.ForStmt)(nil), (*ast.SwitchStmt)(nil)}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder(nodes, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			parenthesized[n.X], parenthesized[n.Y] = true, true
			return
		case *ast.IfStmt:
			parenthesized[n.Cond] = true
			return
		case *ast.ForStmt:
			if n.Cond != nil {
				parenthesized[n.Cond] = true
			}
			return
		case *ast.SwitchStmt:
			if n.Tag != nil {
				parenthesized[n.Tag] = true
			}
			return
		}
		node := n.(*ast.UnaryExpr)
		if node.Op != token.NOT {
			return
		}
		expr, ok := ast.Unparen(node.X).(*ast.BinaryExpr)
		if !ok || hasFloats(expr) {
			return
		}
		neg := check.NegateDeMorgan(expr, false)
		negr := check.NegateDeMorgan(expr, true)
		nc, ok := check.CopyExpr(neg)
		if !ok {
			return
		}
		ns := check.SimplifyParentheses(nc)
		nrc, ok := check.CopyExpr(negr)
		if !ok {
			return
		}
		nrs := check.SimplifyParentheses(nrc)
		var bn, bnr, bns, bnrs string
		if parenthesized[node] {
			bn = render(&ast.ParenExpr{X: neg})
			bnr = render(&ast.ParenExpr{X: negr})
			bns = render(&ast.ParenExpr{X: ns})
			bnrs = render(&ast.ParenExpr{X: nrs})
		} else {
			bn = render(neg)
			bnr = render(negr)
			bns = render(ns)
			bnrs = render(nrs)
		}
		replace := func(message, text string) analysis.SuggestedFix {
			return analysis.SuggestedFix{Message: message, TextEdits: []analysis.TextEdit{{Pos: node.Pos(), End: node.End(), NewText: []byte(text)}}}
		}
		fixes := []analysis.SuggestedFix{replace("Apply De Morgan's law", bn)}
		if bn != bns {
			fixes = append(fixes, replace("Apply De Morgan's law & simplify", bns))
		}
		if bn != bnr {
			fixes = append(fixes, replace("Apply De Morgan's law recursively", bnr))
			if bnr != bnrs {
				fixes = append(fixes, replace("Apply De Morgan's law recursively & simplify", bnrs))
			}
		}
		r.Report(node, "could apply De Morgan's law", fixes...)
	})
	return nil, nil
}
