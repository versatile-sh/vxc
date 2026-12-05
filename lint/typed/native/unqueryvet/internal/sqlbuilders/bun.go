package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const bunPkgPath = "github.com/uptrace/bun"

type bunChecker struct{}

func newBunChecker() *bunChecker {
	return &bunChecker{}
}

func (c *bunChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return isTypeFromPackage(info, sel.X, bunPkgPath)
}

func (c *bunChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	methodName := sel.Sel.Name

	if methodName == "ColumnExpr" || methodName == "Column" {
		for _, arg := range call.Args {
			if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				value := strings.Trim(lit.Value, "`\"")
				if value == "*" {
					return &SelectStarViolation{
						Pos:     call.Pos(),
						End:     call.End(),
						Message: "bun " + methodName + "(\"*\") - explicitly specify columns",
						Builder: "bun",
						Context: "explicit_star",
					}
				}
			}
		}
	}

	if methodName == "NewRaw" || methodName == "Raw" {
		for _, arg := range call.Args {
			if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				value := strings.Trim(lit.Value, "`\"")
				upperValue := strings.ToUpper(value)
				if strings.Contains(upperValue, "SELECT *") {
					return &SelectStarViolation{
						Pos:     call.Pos(),
						End:     call.End(),
						Message: "bun Raw() with SELECT * - specify columns explicitly",
						Builder: "bun",
						Context: "raw_select_star",
					}
				}
			}
		}
	}

	return nil
}

func (c *bunChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {
	var violations []*SelectStarViolation

	hasNewSelect := false
	hasColumn := false
	var selectCall *ast.CallExpr

	current := call
	for current != nil {
		sel, ok := current.Fun.(*ast.SelectorExpr)
		if !ok {
			break
		}

		switch sel.Sel.Name {
		case "NewSelect":
			hasNewSelect = true
			selectCall = current
		case "Column", "ColumnExpr":
			hasColumn = true

			for _, arg := range current.Args {
				if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					value := strings.Trim(lit.Value, "`\"")
					if value == "*" {
						violations = append(violations, &SelectStarViolation{
							Pos:     current.Pos(),
							End:     current.End(),
							Message: "bun Column(\"*\") in chain - specify columns explicitly",
							Builder: "bun",
							Context: "chained_star",
						})
					}
				}
			}
		case "Scan", "Exec":

			if hasNewSelect && !hasColumn && selectCall != nil {
				violations = append(violations, &SelectStarViolation{
					Pos:     selectCall.Pos(),
					End:     current.End(),
					Message: "bun NewSelect() with Scan/Exec without Column() defaults to SELECT *",
					Builder: "bun",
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
