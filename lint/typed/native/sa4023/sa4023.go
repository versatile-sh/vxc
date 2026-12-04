// Package sa4023 is staticcheck's SA4023: a comparison of an interface value with untyped nil that can never be true,
// because the value is always typed.
package sa4023

import (
	"fmt"
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/facts/nilness"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports x == nil and x != nil where x is an interface value that holds a concrete value, or the result of a
// function that never returns a nil interface value but may return a typed nil.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4023",
	Doc:      "Impossible comparison of interface value with untyped nil",
	URL:      "https://staticcheck.dev/docs/checks/#SA4023",
	Requires: []*analysis.Analyzer{buildir.Analyzer, nilness.Analyzer},
	Run:      run,
}

func qualifier(op token.Token) string {
	switch op {
	case token.EQL:
		return "never"
	case token.NEQ:
		return "always"
	default:
		panic("unreachable")
	}
}

func run(pass *analysis.Pass) (any, error) {
	irpkg := pass.ResultOf[buildir.Analyzer].(*buildir.IR)
	nilnessRes := pass.ResultOf[nilness.Analyzer].(*nilness.Lookup)
	for _, fn := range irpkg.SrcFuncs {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				binop, ok := instr.(*ir.BinOp)
				if !ok || binop.Op != token.EQL && binop.Op != token.NEQ {
					continue
				}
				if _, param := binop.X.Type().(*types.TypeParam); !types.IsInterface(binop.X.Type()) || param {
					continue
				}
				k, ok := binop.Y.(*ir.Const)
				if !ok || !k.IsNil() {
					continue
				}
				var idx int
				var obj *types.Func
				switch x := irutil.Flatten(binop.X).(type) {
				case *ir.Call:
					callee := x.Call.StaticCallee()
					if callee == nil {
						continue
					}
					obj, _ = callee.Object().(*types.Func)
					idx = 0
				case *ir.Extract:
					call, ok := irutil.Flatten(x.Tuple).(*ir.Call)
					if !ok {
						continue
					}
					callee := call.Call.StaticCallee()
					if callee == nil {
						continue
					}
					obj, _ = callee.Object().(*types.Func)
					idx = x.Index
				case *ir.MakeInterface:
					q := qualifier(binop.Op)
					if len(typeutil.NewTypeSet(x.X.Type()).Terms) == 0 {
						continue
					}
					if related, ok := irreport.Related(x.X, "the lhs of the comparison gets its value from here and has a concrete type"); ok {
						irreport.Report(pass, binop, fmt.Sprintf("this comparison is %s true", q), related)
					} else {
						irreport.Report(pass, binop,
							fmt.Sprintf("this comparison is %s true; the lhs of the comparison has been assigned a concretely typed value", q))
					}
					continue
				}
				if obj == nil {
					continue
				}
				nillity := nilnessRes.Nilness(obj, idx)
				if nillity.Outer == nilness.NeverNil &&
					(nillity.Inner == nilness.MaybeNil || nillity.Inner == nilness.AlwaysNil) &&
					!check.InTest(pass, binop.Pos()) &&
					!irutil.IsTrivial(irpkg.Pkg.Prog.FuncValue(obj)) {
					var related []analysis.RelatedInformation
					if r, ok := irreport.Related(binop.X, fmt.Sprintf("the lhs of the comparison is the %s return value of this function call", ordinal(idx+1))); ok {
						related = append(related, r)
					}
					if r, ok := irreport.Related(obj, fmt.Sprintf("%s never returns a nil interface value", typeutil.FuncName(obj))); ok {
						related = append(related, r)
					}
					irreport.Report(pass, binop, fmt.Sprintf("this comparison is %s true", qualifier(binop.Op)), related...)
				}
			}
		}
	}
	return nil, nil
}

func ordinal(n int) string {
	suffix := "th"
	if n < 10 || n > 20 {
		switch n % 10 {
		case 0:
			suffix = "th"
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		default:
			suffix = "th"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}
