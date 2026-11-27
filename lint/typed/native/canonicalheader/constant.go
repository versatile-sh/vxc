package canonicalheader

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

type constantString struct {
	originalValue string
	pos, end      token.Pos
}

func newConstantKey(info *types.Info, ident *ast.Ident) (constantString, bool) {
	c, ok := info.ObjectOf(ident).(*types.Const)
	if !ok {
		return constantString{}, false
	}
	return constantString{originalValue: constant.StringVal(c.Val()), pos: ident.Pos(), end: ident.End()}, true
}

func (c constantString) diagnostic(canonical string) analysis.Diagnostic {
	return analysis.Diagnostic{
		Pos:     c.pos,
		End:     c.end,
		Message: fmt.Sprintf("use %q instead of %q", canonical, c.originalValue),
	}
}

func (c constantString) value() string {
	return c.originalValue
}
