package typeparams

import (
	"errors"
	"fmt"
	"go/types"
)

// ErrEmptyTypeSet reports a type set that holds no type.
var ErrEmptyTypeSet = errors.New("empty type set")

// NormalTerms returns the normalized structural terms of typ, as x/tools v0.28 internal/typeparams did.
// It errors on an invalid, too complex or empty type set; no terms and no error mean an unrestricted one.
func NormalTerms(typ types.Type) ([]*types.Term, error) {
	switch typ := typ.Underlying().(type) {
	case *types.TypeParam:
		return structuralTerms(typ)
	case *types.Union:
		return computeTermSet(typ)
	case *types.Interface:
		return computeTermSet(typ)
	default:
		return []*types.Term{types.NewTerm(false, typ)}, nil
	}
}

func structuralTerms(tparam *types.TypeParam) ([]*types.Term, error) {
	constraint := tparam.Constraint()
	if constraint == nil {
		return nil, fmt.Errorf("%s has nil constraint", tparam)
	}
	iface, _ := constraint.Underlying().(*types.Interface)
	if iface == nil {
		return nil, fmt.Errorf("constraint is %T, not *types.Interface", constraint.Underlying())
	}
	return computeTermSet(iface)
}

func computeTermSet(typ types.Type) ([]*types.Term, error) {
	tset, err := computeTermSetInternal(typ, make(map[types.Type]*termSet), 0)
	if err != nil {
		return nil, err
	}
	if tset.terms.isEmpty() {
		return nil, ErrEmptyTypeSet
	}
	if tset.terms.isAll() {
		return nil, nil
	}
	var terms []*types.Term
	for _, term := range tset.terms {
		terms = append(terms, types.NewTerm(term.tilde, term.typ))
	}
	return terms, nil
}
