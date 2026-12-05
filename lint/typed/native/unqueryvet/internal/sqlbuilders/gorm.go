package sqlbuilders

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const gormPkgPath = "gorm.io/gorm"

type gormChecker struct{}

func newGORMChecker() *gormChecker {
	return &gormChecker{}
}

func (c *gormChecker) isApplicable(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return isTypeFromPackage(info, sel.X, gormPkgPath)
}

func (c *gormChecker) checkSelectStar(call *ast.CallExpr) *SelectStarViolation {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	switch sel.Sel.Name {
	case "Select":
		return c.checkSelectMethod(call)
	case "Raw":
		return c.checkRawMethod(call, "GORM Raw() with SELECT * - specify columns explicitly")
	case "Exec":
		return c.checkRawMethod(call, "GORM Exec() with SELECT * - specify columns explicitly")
	}

	return nil
}

func (c *gormChecker) checkSelectMethod(call *ast.CallExpr) *SelectStarViolation {
	for _, arg := range call.Args {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}

		value := strings.Trim(lit.Value, "`\"")
		if value == "*" {
			return &SelectStarViolation{
				Pos:     call.Pos(),
				End:     call.End(),
				Message: "GORM Select(\"*\") - explicitly specify columns",
				Builder: "gorm",
				Context: "explicit_star",
			}
		}

		if strings.Contains(strings.ToUpper(value), "SELECT *") {
			return &SelectStarViolation{
				Pos:     call.Pos(),
				End:     call.End(),
				Message: "GORM Select() contains SELECT * - specify columns explicitly",
				Builder: "gorm",
				Context: "raw_select_star",
			}
		}
	}
	return nil
}

func (c *gormChecker) checkRawMethod(call *ast.CallExpr, message string) *SelectStarViolation {
	for _, arg := range call.Args {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}

		value := strings.Trim(lit.Value, "`\"")
		if strings.Contains(strings.ToUpper(value), "SELECT *") {
			return &SelectStarViolation{
				Pos:     call.Pos(),
				End:     call.End(),
				Message: message,
				Builder: "gorm",
				Context: "raw_select_star",
			}
		}
	}
	return nil
}

type gormChainState struct {
	hasModel  bool
	hasSelect bool
	modelCall *ast.CallExpr
}

func (c *gormChecker) checkChainedCalls(call *ast.CallExpr) []*SelectStarViolation {
	var violations []*SelectStarViolation
	state := &gormChainState{}

	current := call
	for current != nil {
		sel, ok := current.Fun.(*ast.SelectorExpr)
		if !ok {
			break
		}

		if v := c.processGormChainMethod(sel.Sel.Name, current, state); v != nil {
			violations = append(violations, v)
		}

		if innerCall, ok := sel.X.(*ast.CallExpr); ok {
			current = innerCall
		} else {
			break
		}
	}

	return violations
}

func (c *gormChecker) processGormChainMethod(methodName string, current *ast.CallExpr, state *gormChainState) *SelectStarViolation {
	switch methodName {
	case "Model", "Table":
		state.hasModel = true
		state.modelCall = current
	case "Select":
		state.hasSelect = true
		return c.checkGormSelectArgs(current)
	case "Find", "First", "Last", "Take", "Scan":
		return c.checkGormTerminalMethod(current, state)
	}
	return nil
}

func (c *gormChecker) checkGormSelectArgs(current *ast.CallExpr) *SelectStarViolation {
	for _, arg := range current.Args {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		if strings.Trim(lit.Value, "`\"") == "*" {
			return &SelectStarViolation{
				Pos:     current.Pos(),
				End:     current.End(),
				Message: "GORM Select(\"*\") in chain - specify columns explicitly",
				Builder: "gorm",
				Context: "chained_star",
			}
		}
	}
	return nil
}

func (c *gormChecker) checkGormTerminalMethod(current *ast.CallExpr, state *gormChainState) *SelectStarViolation {
	if state.hasModel && !state.hasSelect && state.modelCall != nil {
		return &SelectStarViolation{
			Pos:     state.modelCall.Pos(),
			End:     current.End(),
			Message: "GORM Model() with Find/First without Select() defaults to SELECT *",
			Builder: "gorm",
			Context: "implicit_star",
		}
	}
	return nil
}
