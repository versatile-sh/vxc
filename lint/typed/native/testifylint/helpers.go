package testifylint

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

type predicate func(pass *analysis.Pass, e ast.Expr) bool

func xor(a, b bool) bool {
	return a != b
}

func anyVal[T any](bools []bool, vals ...T) (T, bool) {
	if len(bools) != len(vals) {
		panic("inconsistent usage of anyVal")
	}
	for i, b := range bools {
		if b {
			return vals[i], true
		}
	}
	var zero T
	return zero, false
}

func anyCondSatisfaction(pass *analysis.Pass, p predicate, vals ...ast.Expr) bool {
	for _, v := range vals {
		if p(pass, v) {
			return true
		}
	}
	return false
}

func isEmptyInterface(pass *analysis.Pass, expr ast.Expr) bool {
	t, ok := pass.TypesInfo.Types[expr]
	if !ok {
		return false
	}
	iface, ok := t.Type.Underlying().(*types.Interface)
	return ok && iface.NumMethods() == 0
}

func newDiagnostic(checker string, rng analysis.Range, msg string, fixes ...analysis.SuggestedFix) *analysis.Diagnostic {
	d := analysis.Diagnostic{
		Pos:      rng.Pos(),
		End:      rng.End(),
		Category: checker,
		Message:  checker + ": " + msg,
	}
	if len(fixes) != 0 {
		d.SuggestedFixes = fixes
	}
	return &d
}

func newUseFunctionDiagnostic(checker string, call *CallMeta, proposedFn string, additionalEdits ...analysis.TextEdit) *analysis.Diagnostic {
	f := proposedFn
	if call.Fn.IsFmt {
		f += "f"
	}
	msg := fmt.Sprintf("use %s.%s", call.SelectorXStr, f)
	return newDiagnostic(checker, call.Range, msg, newSuggestedFuncReplacement(call, proposedFn, additionalEdits...))
}

func newSuggestedFuncReplacement(call *CallMeta, proposedFn string, additionalEdits ...analysis.TextEdit) analysis.SuggestedFix {
	if call.Fn.IsFmt {
		proposedFn += "f"
	}
	return analysis.SuggestedFix{
		Message:   fmt.Sprintf("Replace `%s` with `%s`", call.Fn.Name, proposedFn),
		TextEdits: append([]analysis.TextEdit{newReplaceFnTextEdit(call.Fn.Range, proposedFn)}, additionalEdits...),
	}
}

func newReplaceFnTextEdit(callFn analysis.Range, proposedFn string) analysis.TextEdit {
	return analysis.TextEdit{Pos: callFn.Pos(), End: callFn.End(), NewText: []byte(proposedFn)}
}

func isComparisonWith(pass *analysis.Pass, e ast.Expr, p predicate, op token.Token) (ast.Expr, bool) {
	be, ok := e.(*ast.BinaryExpr)
	if !ok || be.Op != op {
		return nil, false
	}
	t1, t2 := p(pass, be.X), p(pass, be.Y)
	if xor(t1, t2) {
		if t1 {
			return be.Y, true
		}
		return be.X, true
	}
	return nil, false
}
