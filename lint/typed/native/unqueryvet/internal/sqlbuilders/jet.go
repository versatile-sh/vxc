package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

const jetPkgPath = "github.com/go-jet/jet"

type jetChecker struct{}

func newJetChecker() *jetChecker {
	return &jetChecker{}
}

func (c *jetChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {

		if ident, ok := call.Fun.(*ast.Ident); ok {
			if info != nil {
				if obj := info.Uses[ident]; obj != nil {
					if pkg := obj.Pkg(); pkg != nil {
						pkgPath := pkg.Path()
						if len(pkgPath) >= len(jetPkgPath) && pkgPath[:len(jetPkgPath)] == jetPkgPath {
							return true
						}
					}
				}
			}
		}
		return false
	}

	return isTypeFromPackage(info, sel.X, jetPkgPath)
}

func (c *jetChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {

	if ident, ok := call.Fun.(*ast.Ident); ok {
		return c.checkIdentCall(call, ident)
	}

	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		return c.checkSelectorCall(call, sel)
	}

	return nil
}

func (c *jetChecker) checkIdentCall(call *ast.CallExpr, ident *ast.Ident) *SelectStarViolation {
	switch ident.Name {
	case "SELECT":
		if slices.ContainsFunc(call.Args, c.isAllColumnsOrStar) {
			return &SelectStarViolation{
				Pos:     call.Pos(),
				End:     call.End(),
				Message: "Jet SELECT with AllColumns/STAR - specify columns explicitly",
				Builder: "jet",
				Context: "explicit_star",
			}
		}
	case "RawStatement":
		return c.checkRawStatementArgs(call, "Jet RawStatement with SELECT * - specify columns explicitly")
	}
	return nil
}

func (c *jetChecker) checkSelectorCall(call *ast.CallExpr, sel *ast.SelectorExpr) *SelectStarViolation {
	methodName := sel.Sel.Name

	switch methodName {
	case "AllColumns":
		return &SelectStarViolation{
			Pos:     call.Pos(),
			End:     call.End(),
			Message: "Jet AllColumns fetches all columns (SELECT *) - specify columns explicitly",
			Builder: "jet",
			Context: "all_columns",
		}
	case "Star":
		return &SelectStarViolation{
			Pos:     call.Pos(),
			End:     call.End(),
			Message: "Jet Star() - avoid SELECT * and specify columns explicitly",
			Builder: "jet",
			Context: "explicit_star",
		}
	case "RawStatement", "Raw":
		return c.checkRawStatementArgs(call, "Jet Raw/RawStatement with SELECT * - specify columns explicitly")
	}

	return nil
}

func (c *jetChecker) checkRawStatementArgs(call *ast.CallExpr, message string) *SelectStarViolation {
	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			value := strings.Trim(lit.Value, "`\"")
			if strings.Contains(strings.ToUpper(value), "SELECT *") {
				return &SelectStarViolation{
					Pos:     call.Pos(),
					End:     call.End(),
					Message: message,
					Builder: "jet",
					Context: "raw_select_star",
				}
			}
		}
	}
	return nil
}

func (c *jetChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {
	var violations []*SelectStarViolation

	current := call
	for current != nil {

		for _, arg := range current.Args {
			if c.isAllColumnsOrStar(arg) {
				violations = append(violations, &SelectStarViolation{
					Pos:     current.Pos(),
					End:     current.End(),
					Message: "Jet SELECT chain contains AllColumns/STAR - specify columns explicitly",
					Builder: "jet",
					Context: "chained_star",
				})
			}
		}

		sel, ok := current.Fun.(*ast.SelectorExpr)
		if !ok {
			break
		}

		if innerCall, ok := sel.X.(*ast.CallExpr); ok {
			current = innerCall
		} else {
			break
		}
	}

	return violations
}

func (c *jetChecker) isAllColumnsOrStar(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:

		return e.Sel.Name == "AllColumns" || e.Sel.Name == "STAR"
	case *ast.CallExpr:

		if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
			return sel.Sel.Name == "AllColumns" || sel.Sel.Name == "Star"
		}
	case *ast.Ident:

		return e.Name == "STAR" || e.Name == "AllColumns"
	}
	return false
}
