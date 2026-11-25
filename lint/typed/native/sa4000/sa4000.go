// Package sa4000 is staticcheck's SA4000: a binary operator with the same expression on both sides.
package sa4000

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x op x for comparison, logical, subtraction, division and bitwise operators, unless x may be a
// floating point value or is a call to a random number generator.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4000",
	Doc:      "Binary operator has identical expressions on both sides",
	URL:      "https://staticcheck.dev/docs/checks/#SA4000",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var random = check.NewSymbols(
	"math/rand.Int", "math/rand.Int31", "math/rand.Int31n", "math/rand.Int63", "math/rand.Int63n", "math/rand.Intn",
	"math/rand.Uint32", "math/rand.Uint64", "math/rand.ExpFloat64", "math/rand.Float32", "math/rand.Float64",
	"math/rand.NormFloat64",
	"(*math/rand.Rand).Int", "(*math/rand.Rand).Int31", "(*math/rand.Rand).Int31n", "(*math/rand.Rand).Int63",
	"(*math/rand.Rand).Int63n", "(*math/rand.Rand).Intn", "(*math/rand.Rand).Uint32", "(*math/rand.Rand).Uint64",
	"(*math/rand.Rand).ExpFloat64", "(*math/rand.Rand).Float32", "(*math/rand.Rand).Float64",
	"(*math/rand.Rand).NormFloat64",
	"math/rand/v2.Int", "math/rand/v2.Int32", "math/rand/v2.Int32N", "math/rand/v2.Int64", "math/rand/v2.Int64N",
	"math/rand/v2.IntN", "math/rand/v2.N", "math/rand/v2.Uint", "math/rand/v2.Uint32", "math/rand/v2.Uint32N",
	"math/rand/v2.Uint64", "math/rand/v2.Uint64N", "math/rand/v2.UintN", "math/rand/v2.ExpFloat64",
	"math/rand/v2.Float32", "math/rand/v2.Float64", "math/rand/v2.NormFloat64",
	"(*math/rand/v2.Rand).Int", "(*math/rand/v2.Rand).Int32", "(*math/rand/v2.Rand).Int32N",
	"(*math/rand/v2.Rand).Int64", "(*math/rand/v2.Rand).Int64N", "(*math/rand/v2.Rand).IntN",
	"(*math/rand/v2.Rand).N", "(*math/rand/v2.Rand).Uint", "(*math/rand/v2.Rand).Uint32",
	"(*math/rand/v2.Rand).Uint32N", "(*math/rand/v2.Rand).Uint64", "(*math/rand/v2.Rand).Uint64N",
	"(*math/rand/v2.Rand).UintN", "(*math/rand/v2.Rand).ExpFloat64", "(*math/rand/v2.Rand).Float32",
	"(*math/rand/v2.Rand).Float64", "(*math/rand/v2.Rand).NormFloat64",
)

func float(t types.Type) bool {
	terms := check.Terms(t)
	if len(terms) == 0 {
		return true
	}
	for _, u := range terms {
		switch u := u.(type) {
		case *types.Basic:
			if u.Kind() == types.Float32 || u.Kind() == types.Float64 {
				return true
			}
		case *types.Array:
			if float(u.Elem()) {
				return true
			}
		case *types.Struct:
			for field := range u.Fields() {
				if float(field.Type()) {
					return true
				}
			}
		}
	}
	return false
}

func empty(e ast.Expr) bool {
	lit, ok := e.(*ast.CompositeLit)
	return ok && len(lit.Elts) == 0
}

func blankComparison(c inspector.Cursor, op *ast.BinaryExpr) bool {
	if !empty(op.X) || !empty(op.Y) {
		return false
	}
	spec, ok := c.Parent().Node().(*ast.ValueSpec)
	if !ok {
		return false
	}
	e, i := c.ParentEdge()
	return e == edge.ValueSpec_Values && spec.Names[i].Name == "_"
}

func same(fset *token.FileSet, x, y ast.Expr) bool {
	if reflect.TypeOf(x) != reflect.TypeOf(y) {
		return false
	}
	if check.Rejects(true) {
		switch x := x.(type) {
		case *ast.Ident:
			return x.Name == y.(*ast.Ident).Name
		case *ast.BasicLit:
			return x.Value == y.(*ast.BasicLit).Value
		}
	}
	return check.Render(fset, x) == check.Render(fset, y)
}

func zeros(x, y ast.Expr) (*ast.BasicLit, bool) {
	l1, ok1 := x.(*ast.BasicLit)
	l2, ok2 := y.(*ast.BasicLit)
	return l1, ok1 && ok2 && l1.Kind == token.INT && l2.Kind == l1.Kind && l1.Value == "0" && l2.Value == l1.Value
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	for c := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Root().Preorder((*ast.BinaryExpr)(nil)) {
		op := c.Node().(*ast.BinaryExpr)
		switch op.Op {
		case token.EQL, token.NEQ:
			if blankComparison(c, op) {
				continue
			}
		case token.SUB, token.QUO, token.AND, token.REM, token.OR, token.XOR, token.AND_NOT,
			token.LAND, token.LOR, token.LSS, token.GTR, token.LEQ, token.GEQ:
		default:
			continue
		}
		if check.Rejects(reflect.TypeOf(op.X) != reflect.TypeOf(op.Y)) || float(pass.TypesInfo.TypeOf(op.X)) {
			continue
		}
		if !same(pass.Fset, op.X, op.Y) {
			continue
		}
		if lit, ok := zeros(op.X, op.Y); ok {
			if _, generated := r.Generator(lit.Pos()); generated {
				continue
			}
		}
		if call, ok := op.X.(*ast.CallExpr); ok && random.Of(pass.TypesInfo, call.Fun) != "" {
			continue
		}
		r.Report(op, fmt.Sprintf("identical expressions on the left and right side of the '%s' operator", op.Op))
	}
	return nil, nil
}
