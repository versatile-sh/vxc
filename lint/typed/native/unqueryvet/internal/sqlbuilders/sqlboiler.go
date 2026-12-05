package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const sqlboilerPkgPath = "github.com/volatiletech/sqlboiler"

type sqlBoilerChecker struct{}

func newSQLBoilerChecker() *sqlBoilerChecker {
	return &sqlBoilerChecker{}
}

func (c *sqlBoilerChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	if isTypeFromPackage(info, sel.X, sqlboilerPkgPath) {
		return true
	}

	if ident, ok := sel.X.(*ast.Ident); ok {
		if info != nil {
			if obj := info.Uses[ident]; obj != nil {

				if pkgName, ok := obj.(*types.PkgName); ok {
					pkgPath := pkgName.Imported().Path()
					if len(pkgPath) >= len(sqlboilerPkgPath) && pkgPath[:len(sqlboilerPkgPath)] == sqlboilerPkgPath {
						return true
					}
				}
			}
		}
	}

	return false
}

func (c *sqlBoilerChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	methodName := sel.Sel.Name

	if methodName == "Select" {

		if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "qm" {
			for _, arg := range call.Args {
				if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					value := strings.Trim(lit.Value, "`\"")
					if value == "*" {
						return &SelectStarViolation{
							Pos:     call.Pos(),
							End:     call.End(),
							Message: "SQLBoiler qm.Select(\"*\") - explicitly specify columns",
							Builder: "sqlboiler",
							Context: "explicit_star",
						}
					}
				}
			}
		}
	}

	return nil
}

func (c *sqlBoilerChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {
	var violations []*SelectStarViolation

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return violations
	}

	if sel.Sel.Name == "All" || sel.Sel.Name == "One" {

		if innerCall, ok := sel.X.(*ast.CallExpr); ok {

			hasSelect := false
			for _, arg := range innerCall.Args {
				if callExpr, ok := arg.(*ast.CallExpr); ok {
					if innerSel, ok := callExpr.Fun.(*ast.SelectorExpr); ok {
						if innerSel.Sel.Name == "Select" {
							hasSelect = true
							break
						}
					}
				}
			}

			if !hasSelect && len(innerCall.Args) == 0 {

				violations = append(violations, &SelectStarViolation{
					Pos:     innerCall.Pos(),
					End:     call.End(),
					Message: "SQLBoiler model().All() without qm.Select() defaults to SELECT *",
					Builder: "sqlboiler",
					Context: "implicit_star",
				})
			}
		}
	}

	return violations
}
