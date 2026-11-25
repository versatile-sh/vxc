// Package sa4003 is staticcheck's SA4003: comparing a value against a bound its type can never cross.
package sa4003

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports an ordered comparison of an integer with 0, an integer literal or a math constant at the limits of
// its type, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4003",
	Doc:      "Comparing unsigned values against negative values is pointless",
	URL:      "https://staticcheck.dev/docs/checks/#SA4003",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func bound(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.BasicLit:
		return x.Kind == token.INT
	case *ast.UnaryExpr:
		return (x.Op == token.ADD || x.Op == token.SUB) && bound(x.X)
	}
	sel, ok := e.(*ast.SelectorExpr)
	return ok && (strings.HasPrefix(sel.Sel.Name, "Max") || strings.HasPrefix(sel.Sel.Name, "Min"))
}

func isLiteral(info *types.Info, e ast.Expr, c constant.Value) bool {
	if c == nil {
		return false
	}
	v, ok := check.IntegerLiteral(info, e)
	return ok && constant.Compare(v, token.EQL, c)
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	isobj := func(expr ast.Expr, name string) bool {
		if name == "" {
			return false
		}
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		obj := info.ObjectOf(sel.Sel)
		path := ""
		if pkg := obj.Pkg(); pkg != nil {
			path = pkg.Path() + "."
		}
		return path+obj.Name() == name
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		expr := n.(*ast.BinaryExpr)
		ordered := expr.Op == token.LSS || expr.Op == token.GTR || expr.Op == token.LEQ || expr.Op == token.GEQ
		if check.Rejects(!ordered || !bound(expr.X) && !bound(expr.Y)) {
			return
		}
		tx := info.TypeOf(expr.X)
		terms := check.Terms(tx)

		var (
			maxMathConst string
			minMathConst string
			maxLiteral   constant.Value
			minLiteral   constant.Value
		)

		allUnsigned := len(terms) > 0
		for _, t := range terms {
			if basic, ok := t.(*types.Basic); !ok || basic.Info()&types.IsUnsigned == 0 {
				allUnsigned = false
				break
			}
		}

		if allUnsigned {
			zero := constant.MakeInt64(0)
			if (expr.Op == token.LSS && isLiteral(info, expr.Y, zero)) ||
				(expr.Op == token.GTR && isLiteral(info, expr.X, zero)) {
				r.ReportHandwritten(expr, fmt.Sprintf("no value of type %s is less than 0", tx))
			}
			if expr.Op == token.GEQ && isLiteral(info, expr.Y, zero) ||
				expr.Op == token.LEQ && isLiteral(info, expr.X, zero) {
				r.ReportHandwritten(expr, fmt.Sprintf("every value of type %s is >= 0", tx))
			}
		}

		if len(terms) == 0 {
			return
		}
		for _, t := range terms[1:] {
			if !types.Identical(terms[0], t) {
				return
			}
		}
		basic, ok := terms[0].(*types.Basic)
		if !ok {
			return
		}

		switch basic.Kind() {
		case types.Uint8:
			maxMathConst = "math.MaxUint8"
			minLiteral = constant.MakeUint64(0)
			maxLiteral = constant.MakeUint64(math.MaxUint8)
		case types.Uint16:
			maxMathConst = "math.MaxUint16"
			minLiteral = constant.MakeUint64(0)
			maxLiteral = constant.MakeUint64(math.MaxUint16)
		case types.Uint32:
			maxMathConst = "math.MaxUint32"
			minLiteral = constant.MakeUint64(0)
			maxLiteral = constant.MakeUint64(math.MaxUint32)
		case types.Uint64, types.Uint:
			maxMathConst = "math.MaxUint64"
			minLiteral = constant.MakeUint64(0)
			maxLiteral = constant.MakeUint64(math.MaxUint64)
		case types.Int8:
			minMathConst = "math.MinInt8"
			maxMathConst = "math.MaxInt8"
			minLiteral = constant.MakeInt64(math.MinInt8)
			maxLiteral = constant.MakeInt64(math.MaxInt8)
		case types.Int16:
			minMathConst = "math.MinInt16"
			maxMathConst = "math.MaxInt16"
			minLiteral = constant.MakeInt64(math.MinInt16)
			maxLiteral = constant.MakeInt64(math.MaxInt16)
		case types.Int32:
			minMathConst = "math.MinInt32"
			maxMathConst = "math.MaxInt32"
			minLiteral = constant.MakeInt64(math.MinInt32)
			maxLiteral = constant.MakeInt64(math.MaxInt32)
		case types.Int64, types.Int:
			minMathConst = "math.MinInt64"
			maxMathConst = "math.MaxInt64"
			minLiteral = constant.MakeInt64(math.MinInt64)
			maxLiteral = constant.MakeInt64(math.MaxInt64)
		}

		x, y, op := expr.X, expr.Y, expr.Op
		switch op {
		case token.GEQ, token.GTR:
		case token.LEQ:
			x, y = y, x
			op = token.GEQ
		case token.LSS:
			x, y = y, x
			op = token.GTR
		default:
			return
		}

		if isobj(y, maxMathConst) || isLiteral(info, y, maxLiteral) {
			r.ReportHandwritten(expr, fmt.Sprintf("no value of type %s is greater than %s", tx, maxMathConst))
		}
		if op == token.GEQ && (isobj(x, maxMathConst) || isLiteral(info, x, maxLiteral)) {
			r.ReportHandwritten(expr, fmt.Sprintf("every value of type %s is <= %s", tx, maxMathConst))
		}

		if !allUnsigned {
			if isobj(x, minMathConst) || isLiteral(info, x, minLiteral) {
				r.ReportHandwritten(expr, fmt.Sprintf("no value of type %s is less than %s", tx, minMathConst))
			}
			if op == token.GEQ && (isobj(y, minMathConst) || isLiteral(info, y, minLiteral)) {
				r.ReportHandwritten(expr, fmt.Sprintf("every value of type %s is >= %s", tx, minMathConst))
			}
		}
	})
	return nil, nil
}
