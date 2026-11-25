// Package qf1003 is staticcheck's QF1003: an if/else-if chain that compares one expression for equality, which a
// tagged switch says more plainly.
package qf1003

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports an if/else-if chain of two or more conditions that each compare the same expression with ==, with
// the fix that turns the chain into a tagged switch.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1003",
	Doc:      "Convert if/else-if chain to tagged switch",
	URL:      "https://staticcheck.dev/docs/checks/#QF1003",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func findSwitchPairs(expr ast.Expr, pairs *[]*ast.BinaryExpr) bool {
	binexpr, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch binexpr.Op {
	case token.EQL:
		if check.MayHaveSideEffects(binexpr.X) || check.MayHaveSideEffects(binexpr.Y) {
			return false
		}
		if len(*pairs) > 0 && !check.Equal(binexpr.X, (*pairs)[0].X) {
			return false
		}
		*pairs = append(*pairs, binexpr)
		return true
	case token.LOR:
		return findSwitchPairs(binexpr.X, pairs) && findSwitchPairs(binexpr.Y, pairs)
	default:
		return false
	}
}

func breaks(body *ast.BlockStmt) bool {
	skip := false
	ast.Inspect(body, func(node ast.Node) bool {
		if branch, ok := node.(*ast.BranchStmt); ok && branch.Tok != token.GOTO {
			skip = true
			return false
		}
		return true
	})
	return skip
}

func run(pass *analysis.Pass) (any, error) {
	chained := map[*ast.IfStmt]bool{}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		ifstmt := n.(*ast.IfStmt)
		els, chain := ifstmt.Else.(*ast.IfStmt)
		if chain {
			chained[els] = true
		}
		if chained[ifstmt] || check.Rejects(!chain) {
			return
		}

		m := map[ast.Expr][]*ast.BinaryExpr{}
		for item := ifstmt; item != nil; {
			if item.Init != nil || item.Body == nil {
				return
			}
			if check.Rejects(!eqOrOr(item.Cond)) {
				return
			}
			if breaks(item.Body) {
				return
			}
			var pairs []*ast.BinaryExpr
			if !findSwitchPairs(item.Cond, &pairs) {
				return
			}
			m[item.Cond] = pairs
			switch els := item.Else.(type) {
			case *ast.IfStmt:
				item = els
			case *ast.BlockStmt, nil:
				item = nil
			default:
				panic(fmt.Sprintf("unreachable: %T", els))
			}
		}

		var x ast.Expr
		for _, pair := range m {
			if len(pair) == 0 {
				continue
			}
			if x == nil {
				x = pair[0].X
			} else if !check.Equal(x, pair[0].X) {
				return
			}
		}
		if x == nil || len(m) < 2 {
			return
		}

		edits := []analysis.TextEdit{{Pos: ifstmt.If, End: ifstmt.If, NewText: []byte(fmt.Sprintf("switch %s {\n", check.Render(pass.Fset, x)))}}
		for item := ifstmt; item != nil; {
			var end token.Pos
			if item.Else != nil {
				end = item.Else.Pos()
			} else {
				end = item.Body.Rbrace
			}

			var conds []string
			for _, cond := range m[item.Cond] {
				y := cond.Y
				if p, ok := y.(*ast.ParenExpr); ok {
					y = p.X
				}
				conds = append(conds, check.Render(pass.Fset, y))
			}
			edits = append(edits,
				analysis.TextEdit{Pos: item.If, End: item.Body.Lbrace + 1, NewText: []byte("case " + strings.Join(conds, ", ") + ":")},
				analysis.TextEdit{Pos: item.Body.Rbrace, End: end})

			switch els := item.Else.(type) {
			case *ast.IfStmt:
				item = els
			case *ast.BlockStmt:
				edits = append(edits, analysis.TextEdit{Pos: els.Lbrace, End: els.Lbrace + 1, NewText: []byte("default:")})
				item = nil
			case nil:
				item = nil
			default:
				panic(fmt.Sprintf("unreachable: %T", els))
			}
		}
		pos, end := check.ShortRange(ifstmt)
		pass.Report(analysis.Diagnostic{
			Pos: pos, End: end,
			Message:        fmt.Sprintf("could use tagged switch on %s", check.Render(pass.Fset, x)),
			SuggestedFixes: []analysis.SuggestedFix{{Message: "Replace with tagged switch", TextEdits: edits}},
		})
	})
	return nil, nil
}

func eqOrOr(e ast.Expr) bool {
	bin, ok := ast.Unparen(e).(*ast.BinaryExpr)
	return ok && (bin.Op == token.EQL || bin.Op == token.LOR)
}
