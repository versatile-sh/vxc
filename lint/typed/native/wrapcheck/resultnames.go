package wrapcheck

import (
	"fmt"
	"go/token"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typeparams"
)

// RangesOverFunc tells whether a range over a value of type t is a range-over-func loop, as cmd/compile decides it:
// the core type of t, which for a type parameter is the intersection of its constraint's terms, is a func.
func RangesOverFunc(t types.Type) bool {
	_, ok := typeparams.CoreType(t).(*types.Signature)
	return ok
}

// ResultNames tells whether the compiler's export data names the unnamed results of fn #rv1, #rv2 and so on, as
// cmd/compile does for a function that returns a value inside a range-over-func loop.
type ResultNames func(fset *token.FileSet, fn *types.Func) bool

var resultNames sync.Map

// SetResultNames makes the analysis of pkg print a callee's signature as the compiler's export data spells it; the
// returned function removes it.
func SetResultNames(pkg *types.Package, r ResultNames) func() {
	resultNames.Store(pkg, r)
	return func() { resultNames.Delete(pkg) }
}

func objectString(pkg *types.Package, fset *token.FileSet, obj types.Object) string {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg() == pkg || fn.Signature().Results().Len() == 0 {
		return obj.String()
	}
	r, ok := resultNames.Load(pkg)
	if !ok || !r.(ResultNames)(fset, fn.Origin()) {
		return obj.String()
	}
	return types.ObjectString(types.NewFunc(fn.Pos(), fn.Pkg(), fn.Name(), renamedResults(fn.Signature())), nil)
}

func renamedResults(sig *types.Signature) *types.Signature {
	res := sig.Results()
	vars := make([]*types.Var, res.Len())
	for i := range vars {
		v := res.At(i)
		if v.Name() == "" || v.Name() == "_" {
			v = types.NewVar(v.Pos(), v.Pkg(), fmt.Sprintf("#rv%d", i+1), v.Type())
		}
		vars[i] = v
	}
	return types.NewSignatureType(sig.Recv(), typeParams(sig.RecvTypeParams()), typeParams(sig.TypeParams()), sig.Params(), types.NewTuple(vars...), sig.Variadic())
}

func typeParams(l *types.TypeParamList) []*types.TypeParam {
	out := make([]*types.TypeParam, l.Len())
	for i := range out {
		tp := l.At(i)
		out[i] = types.NewTypeParam(types.NewTypeName(tp.Obj().Pos(), tp.Obj().Pkg(), tp.Obj().Name(), nil), tp.Constraint())
	}
	return out
}
