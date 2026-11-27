package canonicalheader

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

type literalString struct {
	originalValue string
	quote         byte
	pos, end      token.Pos
}

func newLiteralString(lit *ast.BasicLit) (literalString, bool) {
	if lit.Kind != token.STRING || len(lit.Value) < 2 {
		return literalString{}, false
	}
	quote := lit.Value[0]
	if quote != '`' && quote != '"' {
		return literalString{}, false
	}
	original, err := strconv.Unquote(lit.Value)
	if err != nil || !utf8.ValidString(original) {
		return literalString{}, false
	}
	return literalString{originalValue: original, quote: quote, pos: lit.Pos(), end: lit.End()}, true
}

func (l literalString) diagnostic(canonical string) analysis.Diagnostic {
	newText := append(append([]byte{l.quote}, canonical...), l.quote)
	return analysis.Diagnostic{
		Pos:     l.pos,
		End:     l.end,
		Message: fmt.Sprintf("use %q instead of %q", canonical, l.originalValue),
		SuggestedFixes: []analysis.SuggestedFix{{
			Message:   fmt.Sprintf("should be replaced %q with %q", l.originalValue, canonical),
			TextEdits: []analysis.TextEdit{{Pos: l.pos, End: l.end, NewText: newText}},
		}},
	}
}

func (l literalString) value() string {
	return l.originalValue
}
