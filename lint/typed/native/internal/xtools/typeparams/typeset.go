// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package typeparams

import (
	"go/types"
	"iter"
	"unsafe"
)

// TypeSet is the normalized type set of a type: its specific terms, or unrestricted, or empty.
type TypeSet struct {
	terms termlist
}

// TypeSetOf returns the type set of t; an ill-formed or too complex type is Unrestricted.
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

// Unrestricted reports whether the type set has no specific terms, such as any or comparable.
func (s TypeSet) Unrestricted() bool { return s.terms == nil }

// Len returns the number of specific terms; zero means unrestricted or empty.
func (s TypeSet) Len() int { return len(s.terms) }

// Term returns the i-th specific term; it panics unless 0 <= i < s.Len().
func (s TypeSet) Term(i int) *types.Term { return asTypesTerm(s.terms[i]) }

// Terms returns an iterator over the specific terms.
func (s TypeSet) Terms() iter.Seq[*types.Term] {
	return func(yield func(*types.Term) bool) {
		for _, t := range s.terms {
			if !yield(asTypesTerm(t)) {
				return
			}
		}
	}
}

// UnderlyingTypes returns an iterator over the underlying types of the specific terms.
func (s TypeSet) UnderlyingTypes() iter.Seq[types.Type] {
	return func(yield func(types.Type) bool) {
		for _, t := range s.terms {
			if !yield(t.typ.Underlying()) {
				return
			}
		}
	}
}

func asTypesTerm(t *term) *types.Term {
	return (*types.Term)(unsafe.Pointer(t))
}

func init() {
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
}
