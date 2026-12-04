package testifylint

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
)

type boolCompare struct {
	ignoreCustomTypes bool
}

func (boolCompare) Name() string { return "bool-compare" }

func (checker boolCompare) Check(pass *analysis.Pass, call *CallMeta) *analysis.Diagnostic {
	newBoolCast := func(e ast.Expr) ast.Expr {
		return &ast.CallExpr{Fun: &ast.Ident{Name: "bool"}, Args: []ast.Expr{e}}
	}
	surviving := func(survivingArg ast.Expr) (ast.Expr, bool) {
		if hasBoolType(pass, survivingArg) {
			return survivingArg, true
		}
		if checker.ignoreCustomTypes {
			return nil, false
		}
		return newBoolCast(survivingArg), true
	}
	newUseFnDiagnostic := func(proposed string, survivingArg ast.Expr, replaceStart, replaceEnd token.Pos) *analysis.Diagnostic {
		arg, ok := surviving(survivingArg)
		if !ok {
			return nil
		}
		return newUseFunctionDiagnostic(checker.Name(), call, proposed, analysis.TextEdit{
			Pos:     replaceStart,
			End:     replaceEnd,
			NewText: []byte(nodeString(pass.Fset, arg)),
		})
	}
	newUseTrueDiagnostic := func(survivingArg ast.Expr, replaceStart, replaceEnd token.Pos) *analysis.Diagnostic {
		return newUseFnDiagnostic("True", survivingArg, replaceStart, replaceEnd)
	}
	newUseFalseDiagnostic := func(survivingArg ast.Expr, replaceStart, replaceEnd token.Pos) *analysis.Diagnostic {
		return newUseFnDiagnostic("False", survivingArg, replaceStart, replaceEnd)
	}
	newNeedSimplifyDiagnostic := func(survivingArg ast.Expr, replaceStart, replaceEnd token.Pos) *analysis.Diagnostic {
		arg, ok := surviving(survivingArg)
		if !ok {
			return nil
		}
		return newDiagnostic(checker.Name(), call.Range, "need to simplify the assertion",
			analysis.SuggestedFix{
				Message: "Simplify the assertion",
				TextEdits: []analysis.TextEdit{{
					Pos:     replaceStart,
					End:     replaceEnd,
					NewText: []byte(nodeString(pass.Fset, arg)),
				}},
			},
		)
	}

	switch call.Fn.NameFTrimmed {
	case "Equal", "EqualValues", "Exactly":
		if len(call.Args) < 2 {
			return nil
		}
		arg1, arg2 := call.Args[0], call.Args[1]
		if anyCondSatisfaction(pass, isEmptyInterface, arg1, arg2) {
			return nil
		}
		if anyCondSatisfaction(pass, isBoolOverride, arg1, arg2) {
			return nil
		}
		t1, t2 := isUntypedTrue(pass, arg1), isUntypedTrue(pass, arg2)
		f1, f2 := isUntypedFalse(pass, arg1), isUntypedFalse(pass, arg2)
		switch {
		case xor(t1, t2):
			survivingArg, _ := anyVal([]bool{t1, t2}, arg2, arg1)
			if call.Fn.NameFTrimmed == "Exactly" && !hasBoolType(pass, survivingArg) {
				return nil
			}
			return newUseTrueDiagnostic(survivingArg, arg1.Pos(), arg2.End())
		case xor(f1, f2):
			survivingArg, _ := anyVal([]bool{f1, f2}, arg2, arg1)
			if call.Fn.NameFTrimmed == "Exactly" && !hasBoolType(pass, survivingArg) {
				return nil
			}
			return newUseFalseDiagnostic(survivingArg, arg1.Pos(), arg2.End())
		}
	case "NotEqual", "NotEqualValues":
		if len(call.Args) < 2 {
			return nil
		}
		arg1, arg2 := call.Args[0], call.Args[1]
		if anyCondSatisfaction(pass, isEmptyInterface, arg1, arg2) {
			return nil
		}
		if anyCondSatisfaction(pass, isBoolOverride, arg1, arg2) {
			return nil
		}
		t1, t2 := isUntypedTrue(pass, arg1), isUntypedTrue(pass, arg2)
		f1, f2 := isUntypedFalse(pass, arg1), isUntypedFalse(pass, arg2)
		switch {
		case xor(t1, t2):
			survivingArg, _ := anyVal([]bool{t1, t2}, arg2, arg1)
			return newUseFalseDiagnostic(survivingArg, arg1.Pos(), arg2.End())
		case xor(f1, f2):
			survivingArg, _ := anyVal([]bool{f1, f2}, arg2, arg1)
			return newUseTrueDiagnostic(survivingArg, arg1.Pos(), arg2.End())
		}
	case "True":
		if len(call.Args) < 1 {
			return nil
		}
		expr := call.Args[0]
		{
			arg1, ok1 := isComparisonWithTrue(pass, expr, token.EQL)
			arg2, ok2 := isComparisonWithFalse(pass, expr, token.NEQ)
			survivingArg, ok := anyVal([]bool{ok1, ok2}, arg1, arg2)
			if ok && !isEmptyInterface(pass, survivingArg) {
				return newNeedSimplifyDiagnostic(survivingArg, expr.Pos(), expr.End())
			}
		}
		{
			arg1, ok1 := isComparisonWithTrue(pass, expr, token.NEQ)
			arg2, ok2 := isComparisonWithFalse(pass, expr, token.EQL)
			arg3, ok3 := isNegation(expr)
			survivingArg, ok := anyVal([]bool{ok1, ok2, ok3}, arg1, arg2, arg3)
			if ok && !isEmptyInterface(pass, survivingArg) {
				return newUseFalseDiagnostic(survivingArg, expr.Pos(), expr.End())
			}
		}
	case "False":
		if len(call.Args) < 1 {
			return nil
		}
		expr := call.Args[0]
		{
			arg1, ok1 := isComparisonWithTrue(pass, expr, token.EQL)
			arg2, ok2 := isComparisonWithFalse(pass, expr, token.NEQ)
			survivingArg, ok := anyVal([]bool{ok1, ok2}, arg1, arg2)
			if ok && !isEmptyInterface(pass, survivingArg) {
				return newNeedSimplifyDiagnostic(survivingArg, expr.Pos(), expr.End())
			}
		}
		{
			arg1, ok1 := isComparisonWithTrue(pass, expr, token.NEQ)
			arg2, ok2 := isComparisonWithFalse(pass, expr, token.EQL)
			arg3, ok3 := isNegation(expr)
			survivingArg, ok := anyVal([]bool{ok1, ok2, ok3}, arg1, arg2, arg3)
			if ok && !isEmptyInterface(pass, survivingArg) {
				return newUseTrueDiagnostic(survivingArg, expr.Pos(), expr.End())
			}
		}
	}
	return nil
}
