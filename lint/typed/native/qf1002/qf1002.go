// Package qf1002 is staticcheck's QF1002: an untagged switch that compares one expression with values.
package qf1002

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

// Analyzer reports a switch without a tag whose every case is x == v or a disjunction of such comparisons on the same
// x, with the fix that switches on x.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1002",
	Doc:      "Convert untagged switch to tagged switch",
	URL:      "https://staticcheck.dev/docs/checks/#QF1002",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func pairs(expr ast.Expr, out *[]*ast.BinaryExpr) bool {
	bin, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch bin.Op {
	case token.EQL:
		if check.MayHaveSideEffects(bin.X) || check.MayHaveSideEffects(bin.Y) {
			return false
		}
		if len(*out) > 0 && !check.Equal(bin.X, (*out)[0].X) {
			return false
		}
		*out = append(*out, bin)
		return true
	case token.LOR:
		return pairs(bin.X, out) && pairs(bin.Y, out)
	default:
		return false
	}
}

func shortRange(s *ast.SwitchStmt) (token.Pos, token.Pos) {
	if s.Init != nil {
		return s.Pos(), s.Init.End() + 1
	}
	return s.Pos(), s.Pos() + token.Pos(len("switch"))
}

func run(pass *analysis.Pass) (any, error) {
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.SwitchStmt)(nil)}, func(n ast.Node) {
		swtch := n.(*ast.SwitchStmt)
		if swtch.Tag != nil || len(swtch.Body.List) == 0 {
			return
		}
		found := make([][]*ast.BinaryExpr, len(swtch.Body.List))
		for i, stmt := range swtch.Body.List {
			for _, cond := range stmt.(*ast.CaseClause).List {
				if !pairs(cond, &found[i]) {
					return
				}
			}
		}
		var x ast.Expr
		for _, pair := range found {
			if len(pair) == 0 {
				continue
			}
			if x == nil {
				x = pair[0].X
			} else if !check.Equal(x, pair[0].X) {
				return
			}
		}
		if x == nil {
			if len(found) > 1 {
				panic("found more than one case clause with no pairs")
			}
			return
		}
		edits := make([]analysis.TextEdit, 0, len(swtch.Body.List)+1)
		for i, stmt := range swtch.Body.List {
			clause := stmt.(*ast.CaseClause)
			if clause.List == nil {
				continue
			}
			var values []string
			for _, bin := range found[i] {
				y := bin.Y
				if p, ok := y.(*ast.ParenExpr); ok {
					y = p.X
				}
				values = append(values, check.Render(pass.Fset, y))
			}
			edits = append(edits, analysis.TextEdit{Pos: clause.List[0].Pos(), End: clause.Colon, NewText: []byte(strings.Join(values, ", "))})
		}
		rendered := check.Render(pass.Fset, x)
		lbrace := swtch.Body.Lbrace
		edits = append(edits, analysis.TextEdit{Pos: lbrace, End: lbrace, NewText: []byte(" " + rendered)})
		pos, end := shortRange(swtch)
		pass.Report(analysis.Diagnostic{
			Pos: pos, End: end,
			Message:        fmt.Sprintf("could use tagged switch on %s", rendered),
			SuggestedFixes: []analysis.SuggestedFix{{Message: "Replace with tagged switch", TextEdits: edits}},
		})
	})
	return nil, nil
}
