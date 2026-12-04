package unused

import (
	"go/types"
)

func lookupMethod(T *types.Interface, pkg *types.Package, name string) (int, *types.Func) {
	if name != "_" {
		for i := 0; i < T.NumMethods(); i++ {
			m := T.Method(i)
			if sameID(m, pkg, name) {
				return i, m
			}
		}
	}
	return -1, nil
}

func sameID(obj types.Object, pkg *types.Package, name string) bool {
	if name != obj.Name() {
		return false
	}

	if obj.Exported() {
		return true
	}

	if pkg == nil || obj.Pkg() == nil {
		return pkg == obj.Pkg()
	}

	return pkg.Path() == obj.Pkg().Path()
}

func implements(V types.Type, T *types.Interface, msV *types.MethodSet) ([]*types.Selection, bool) {
	if T.Empty() {
		return nil, true
	}

	if ityp, _ := V.Underlying().(*types.Interface); ityp != nil {
		for m := range T.Methods() {
			_, obj := lookupMethod(ityp, m.Pkg(), m.Name())
			switch {
			case obj == nil:
				return nil, false
			case !types.Identical(obj.Type(), m.Type()):
				return nil, false
			}
		}
		return nil, true
	}

	var sels []*types.Selection

	mapping := map[*types.TypeParam]types.Type{}
	for m := range T.Methods() {
		sel := msV.Lookup(m.Pkg(), m.Name())
		if sel == nil {
			return nil, false
		}

		f, _ := sel.Obj().(*types.Func)
		if f == nil {
			return nil, false
		}

		if ok := unify(f.Type(), m.Type(), mapping); !ok {
			return nil, false
		}

		sels = append(sels, sel)
	}
	for tparam, targ := range mapping {
		if !satisfiesConstraint(targ, tparam) {
			return nil, false
		}
	}
	return sels, true
}

func satisfiesConstraint(t types.Type, tp *types.TypeParam) bool {
	if t == nil {
		return true
	}
	bound := tp.Constraint().Underlying().(*types.Interface)
	return types.Satisfies(t, bound)
}
