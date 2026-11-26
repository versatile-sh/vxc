package typeparams

import (
	"go/types"
)

// CoreType returns the core type of T: its underlying type, the one channel type its type-set terms share, or nil.
func CoreType(T types.Type) types.Type {
	U := T.Underlying()
	if _, ok := U.(*types.Interface); !ok {
		return U
	}

	terms, err := NormalTerms(U)
	if len(terms) == 0 || err != nil {

		return nil
	}

	U = terms[0].Type().Underlying()
	var identical int
	for identical = 1; identical < len(terms); identical++ {
		if !types.Identical(U, terms[identical].Type().Underlying()) {
			break
		}
	}

	if identical == len(terms) {

		return U
	}
	ch, ok := U.(*types.Chan)
	if !ok {
		return nil
	}

	for chans := identical; chans < len(terms); chans++ {
		curr, ok := terms[chans].Type().Underlying().(*types.Chan)
		if !ok {
			return nil
		}
		if !types.Identical(ch.Elem(), curr.Elem()) {
			return nil
		}
		if ch.Dir() == types.SendRecv {

			ch = curr
		} else if curr.Dir() != types.SendRecv && ch.Dir() != curr.Dir() {

			return nil
		}
	}
	return ch
}

// NormalTerms returns the terms of the type set of typ; a type that is not an interface is its own single term.
func NormalTerms(typ types.Type) ([]*types.Term, error) {
	switch typ := typ.Underlying().(type) {
	case *types.TypeParam:
		return StructuralTerms(typ)
	case *types.Union:
		return UnionTermSet(typ)
	case *types.Interface:
		return InterfaceTermSet(typ)
	default:
		return []*types.Term{types.NewTerm(false, typ)}, nil
	}
}
