// Package sa9006 is staticcheck's SA9006: a shift of a fixed-size integer by at least its width.
package sa9006

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports x << n, x >> n, x <<= n and x >>= n where x has a sized integer type and the constant n is at least
// its number of bits.
var Analyzer = &analysis.Analyzer{
	Name:     "SA9006",
	Doc:      "Dubious bit shifting of a fixed size integer value",
	URL:      "https://staticcheck.dev/docs/checks/#SA9006",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		switch e := n.(type) {
		case *ast.AssignStmt:
			if e.Tok == token.SHL_ASSIGN || e.Tok == token.SHR_ASSIGN {
				dubious(pass, e, e.Lhs[0], e.Rhs[0])
			}
		case *ast.BinaryExpr:
			if e.Op == token.SHL || e.Op == token.SHR {
				dubious(pass, e, e.X, e.Y)
			}
		}
	})
	return nil, nil
}

func dubious(pass *analysis.Pass, n ast.Node, x, y ast.Expr) {
	typ, ok := pass.TypesInfo.TypeOf(x).Underlying().(*types.Basic)
	if !ok {
		return
	}
	switch typ.Kind() {
	case types.Int8, types.Int16, types.Int32, types.Int64, types.Uint8, types.Uint16, types.Uint32, types.Uint64:
	default:
		return
	}
	bits := pass.TypesSizes.Sizeof(typ) * 8
	tv := pass.TypesInfo.Types[y]
	if tv.Value == nil || tv.Value.Kind() != constant.Int {
		return
	}
	shift, exact := constant.Int64Val(tv.Value)
	if exact && shift >= bits {
		pass.Report(analysis.Diagnostic{Pos: n.Pos(), End: n.End(), Message: fmt.Sprintf("shifting %d-bit value by %d bits will always clear it", bits, shift)})
	}
}
