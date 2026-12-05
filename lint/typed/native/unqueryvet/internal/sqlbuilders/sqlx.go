package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const sqlxPkgPath = "github.com/jmoiron/sqlx"

type sqlxChecker struct{}

func newSQLxChecker() *sqlxChecker {
	return &sqlxChecker{}
}

func (c *sqlxChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return isTypeFromPackage(info, sel.X, sqlxPkgPath)
}

func (c *sqlxChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	methodName := sel.Sel.Name

	queryArgIndex := 0
	switch methodName {
	case "Select", "Get":

		queryArgIndex = 1
	case "Queryx", "QueryRowx", "MustExec", "NamedExec":

		queryArgIndex = 0
	case "NamedQuery":

		queryArgIndex = 0
	default:
		return nil
	}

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
				Message: "sqlx " + methodName + "() with SELECT * - specify columns explicitly",
				Builder: "sqlx",
				Context: "raw_select_star",
			}
		}
	}

	return nil
}

func (c *sqlxChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {

	return nil
}
