package sqlbuilders

import (
	"go/ast"
	"go/types"
)

const entPkgPath = "entgo.io/ent"

type entChecker struct{}

func newEntChecker() *entChecker {
	return &entChecker{}
}

func (c *entChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return isTypeFromPackage(info, sel.X, entPkgPath)
}

func (c *entChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {

	return nil
}

func (c *entChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {
	var violations []*SelectStarViolation

	hasQuery := false
	hasSelect := false
	var queryCall *ast.CallExpr

	current := call
	for current != nil {
		sel, ok := current.Fun.(*ast.SelectorExpr)
		if !ok {
			break
		}

		switch sel.Sel.Name {
		case "Query":
			hasQuery = true
			queryCall = current
		case "Select":
			hasSelect = true
		case "All", "Only", "OnlyX", "First", "FirstX":

			if hasQuery && !hasSelect && queryCall != nil {
				violations = append(violations, &SelectStarViolation{
					Pos:     queryCall.Pos(),
					End:     current.End(),
					Message: "ent Query() with All/Only without Select() fetches all columns - use Select() to specify columns",
					Builder: "ent",
					Context: "implicit_star",
				})
			}
		}

		if innerCall, ok := sel.X.(*ast.CallExpr); ok {
			current = innerCall
		} else {
			break
		}
	}

	return violations
}
