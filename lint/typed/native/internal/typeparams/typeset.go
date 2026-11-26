package typeparams

import (
	"go/types"
	"iter"
	"unsafe"
)

// TypeSet is the set of terms of a type, or of a type parameter's constraint.
type TypeSet struct {
	terms termlist
}

// TypeSetOf returns the type set of t, using the constraint for a type parameter.
func TypeSetOf(t types.Type) TypeSet {

	typ := types.Unalias(t)
	if named, ok := typ.(*types.Named); ok {
		typ = named.Underlying()
	}
	switch typ := typ.(type) {
	case *types.TypeParam:
		constraint := typ.Constraint()
		if constraint == nil {
			return TypeSet{}
		}
		iface, ok := constraint.Underlying().(*types.Interface)
		if !ok {
			return TypeSet{}
		}
		return termSetOf(iface)

	case *types.Interface, *types.Union:
		return termSetOf(typ)

	default:

		single := &struct {
			term term
			list [1]*term
		}{term: term{false, t}}
		single.list[0] = &single.term
		return TypeSet{terms: single.list[:]}
	}
}

func termSetOf(typ types.Type) TypeSet {

	if iface, ok := typ.(*types.Interface); ok && iface.IsMethodSet() {
		return TypeSet{}
	}

	tset, err := computeTermSetInternal(typ, make(map[types.Type]*termSet), 0)
	switch {
	case err != nil:
		return TypeSet{}
	case tset.terms.isAll():
		return TypeSet{}
	case tset.terms.isEmpty():
		return TypeSet{terms: termlist{}}
	default:
		return TypeSet{terms: tset.terms}
	}
}

// Unrestricted reports whether the type set admits every type.
func (s TypeSet) Unrestricted() bool { return s.terms == nil }

// Len returns the number of terms in the type set.
func (s TypeSet) Len() int { return len(s.terms) }

// Term returns the i-th term of the type set.
func (s TypeSet) Term(i int) *types.Term { return asTypesTerm(s.terms[i]) }

// Terms yields each term of the type set in order.
func (s TypeSet) Terms() iter.Seq[*types.Term] {
	return func(yield func(*types.Term) bool) {
		for _, t := range s.terms {
			if !yield(asTypesTerm(t)) {
				return
			}
		}
	}
}

// UnderlyingTypes yields the underlying type of each term of the type set.
func (s TypeSet) UnderlyingTypes() iter.Seq[types.Type] {
	return func(yield func(types.Type) bool) {
		for _, t := range s.terms {
			if !yield(t.typ.Underlying()) {
				return
			}
		}
	}
}

// String renders the type set: the unrestricted set, the empty set, or its terms.
func (s TypeSet) String() string {
	switch {
	case s.terms == nil:
		return "𝓤"
	case len(s.terms) == 0:
		return "∅"
	default:
		return s.terms.String()
	}
}

func asTypesTerm(t *term) *types.Term {
	return (*types.Term)(unsafe.Pointer(t))
}

var _ = termLayoutOK()

func termLayoutOK() bool {
	if unsafe.Sizeof(term{}) != unsafe.Sizeof(types.Term{}) {
		panic("internal error: typeparams.term and types.Term differ in size")
	}
	for _, tilde := range []bool{false, true} {
		typ := types.Typ[types.Int]
		got := asTypesTerm(&term{tilde, typ})
		if got.Tilde() != tilde || got.Type() != typ {
			panic("internal error: typeparams.term and types.Term differ in layout")
		}
	}
	return true
}
