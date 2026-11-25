// Package s1034 is staticcheck's S1034: a type switch whose cases assert the switched value again.
package s1034

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports switch x.(type) without a binding whose single-type cases assert x to the case's type, with each
// assertion as related information and, when no case asserts anything else, the fix that binds the result.
var Analyzer = &analysis.Analyzer{
	Name:     "S1034",
	Doc:      "Use result of type assertion to simplify cases",
	URL:      "https://staticcheck.dev/docs/checks/#S1034",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func switched(stmt *ast.TypeSwitchStmt) (*ast.TypeAssertExpr, *ast.Ident) {
	if stmt.Init != nil {
		return nil, nil
	}
	es, ok := stmt.Assign.(*ast.ExprStmt)
	if !ok {
		return nil, nil
	}
	expr, ok := ast.Unparen(es.X).(*ast.TypeAssertExpr)
	if !ok {
		return nil, nil
	}
	ident, ok := ast.Unparen(expr.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	return expr, ident
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.TypeSwitchStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.TypeSwitchStmt)
		expr, ident := switched(stmt)
		if expr == nil {
			return
		}
		x := info.ObjectOf(ident)
		var allOffenders []*ast.TypeAssertExpr
		canSuggestFix := true
		for _, clause := range stmt.Body.List {
			clause := clause.(*ast.CaseClause)
			if len(clause.List) != 1 {
				continue
			}
			hasUnrelatedAssertion := false
			var offenders []*ast.TypeAssertExpr
			ast.Inspect(clause, func(node ast.Node) bool {
				assert2, ok := node.(*ast.TypeAssertExpr)
				if !ok {
					return true
				}
				ident, ok := assert2.X.(*ast.Ident)
				if !ok || info.ObjectOf(ident) != x || !types.Identical(info.TypeOf(clause.List[0]), info.TypeOf(assert2.Type)) {
					hasUnrelatedAssertion = true
					return false
				}
				offenders = append(offenders, assert2)
				return true
			})
			if !hasUnrelatedAssertion {
				allOffenders = append(allOffenders, offenders...)
			}
			canSuggestFix = canSuggestFix && !hasUnrelatedAssertion
		}
		if len(allOffenders) == 0 || r.Generated(expr.Pos()) {
			return
		}
		related := make([]analysis.RelatedInformation, 0, len(allOffenders))
		for _, offender := range allOffenders {
			related = append(related, analysis.RelatedInformation{Pos: offender.Pos(), End: offender.End(), Message: "could eliminate this type assertion"})
		}
		name := check.Render(pass.Fset, ident)
		d := analysis.Diagnostic{
			Pos: expr.Pos(), End: expr.End(),
			Message: fmt.Sprintf("assigning the result of this type assertion to a variable (switch %s := %s.(type)) could eliminate type assertions in switch cases", name, name),
			Related: related,
		}
		if canSuggestFix {
			bind := &ast.AssignStmt{Lhs: []ast.Expr{ident}, Tok: token.DEFINE, Rhs: []ast.Expr{expr}}
			edits := []analysis.TextEdit{{Pos: expr.Pos(), End: expr.End(), NewText: []byte(check.Render(pass.Fset, bind))}}
			for _, offender := range allOffenders {
				edits = append(edits, analysis.TextEdit{Pos: offender.Pos(), End: offender.End(), NewText: []byte(check.Render(pass.Fset, offender.X))})
			}
			d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Simplify type switch", TextEdits: edits}}
		}
		pass.Report(d)
	})
	return nil, nil
}
