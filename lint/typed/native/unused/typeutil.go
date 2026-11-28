package unused

import (
	"go/types"

	"golang.org/x/exp/typeparams"
)

func coreType(typ types.Type) types.Type {
	if _, ok := typ.(*types.TypeParam); !ok {
		switch u := typ.Underlying().(type) {
		case *types.Interface, *types.Union:
		default:
			if u == types.Typ[types.Invalid] {
				return nil
			}
			return u
		}
	}
	terms, err := typeparams.NormalTerms(typ)
	if err != nil || len(terms) == 0 {
		return nil
	}
	core := terms[0].Type().Underlying()
	for _, term := range terms[1:] {
		ut := term.Type().Underlying()
		if types.Identical(core, ut) {
			continue
		}
		ch1, ok := core.(*types.Chan)
		if !ok {
			return nil
		}
		ch2, ok := ut.(*types.Chan)
		if !ok {
			return nil
		}
		if !types.Identical(ch1.Elem(), ch2.Elem()) {
			return nil
		}
		if ch1.Dir() == types.SendRecv {
			core = ut
		} else if ch2.Dir() == types.SendRecv {
			continue
		} else if ch1.Dir() != ch2.Dir() {
			return nil
		}
	}
	return core
}

func dereference(t types.Type) types.Type {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}
