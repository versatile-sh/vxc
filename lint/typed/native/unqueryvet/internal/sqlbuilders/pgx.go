package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const pgxPkgPath = "github.com/jackc/pgx"

type pgxChecker struct{}

func newPGXChecker() *pgxChecker {
	return &pgxChecker{}
}

func (c *pgxChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return isTypeFromPackage(info, sel.X, pgxPkgPath)
}

func (c *pgxChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	methodName := sel.Sel.Name

	switch methodName {
	case "Query", "QueryRow", "Exec", "Prepare", "QueryFunc":

	default:
		return nil
	}

	const queryArgIndex = 1
	if queryArgIndex >= len(call.Args) {
		return nil
	}

	arg := call.Args[queryArgIndex]
	if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		value := strings.Trim(lit.Value, "`\"")
		upperValue := strings.ToUpper(value)
		if strings.Contains(upperValue, "SELECT *") {
			return &SelectStarViolation{
				Pos:     call.Pos(),
				End:     call.End(),
				Message: "pgx " + methodName + "() with SELECT * - specify columns explicitly",
				Builder: "pgx",
				Context: "raw_select_star",
			}
		}
	}

	return nil
}

func (c *pgxChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {

	return nil
}
