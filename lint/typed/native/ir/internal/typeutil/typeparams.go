package typeutil

import (
	"errors"
	"go/types"

	"golang.org/x/exp/typeparams"
)

// TypeSet is the set of terms of a type, and whether it is unrestricted.
type TypeSet struct {
	Terms []*types.Term
	empty bool
}

// NewTypeSet returns the type set of typ; a type that is neither a type parameter nor an interface is its own single
// term.
func NewTypeSet(typ types.Type) TypeSet {
	if u, ok := singleTerm(typ); ok {
		if u == nil {
			return TypeSet{nil, true}
		}
		return TypeSet{[]*types.Term{types.NewTerm(false, typ)}, false}
	}
	terms, err := typeparams.NormalTerms(typ)
	if err != nil {
		if errors.Is(err, typeparams.ErrEmptyTypeSet) {
			return TypeSet{nil, true}
		} else {
			return TypeSet{nil, false}
		}
	}
	return TypeSet{terms, false}
}

// CoreType returns the type set's core type, or nil if it has none. The function only looks at type terms and may thus
// return core types for some empty type sets, such as 'interface { map[int]string; foo() }'.
func (ts TypeSet) CoreType() types.Type {
	if len(ts.Terms) == 0 {
		return nil
	}
	typ := ts.Terms[0].Type().Underlying()
	for _, term := range ts.Terms[1:] {
		ut := term.Type().Underlying()
		if types.Identical(typ, ut) {
			continue
		}

		ch1, ok := typ.(*types.Chan)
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
			typ = ut
		} else if ch2.Dir() == types.SendRecv {
			continue
		} else if ch1.Dir() != ch2.Dir() {
			return nil
		}
	}
	return typ
}

// CoreType is a wrapper for NewTypeSet(typ).CoreType()
func CoreType(typ types.Type) types.Type {
	if u, ok := singleTerm(typ); ok {
		return u
	}
	return NewTypeSet(typ).CoreType()
}

func singleTerm(typ types.Type) (types.Type, bool) {
	if _, ok := typ.(*types.TypeParam); ok {
		return nil, false
	}
	switch u := typ.Underlying().(type) {
	case *types.Interface, *types.Union:
		return nil, false
	default:
		if u == types.Typ[types.Invalid] {
			return nil, true
		}
		return u, true
	}
}
