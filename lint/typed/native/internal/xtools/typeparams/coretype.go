// Code generated from golang.org/x/tools@v0.53.0/internal/typeparams/coretype.go; DO NOT EDIT.

// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package typeparams

import (
	"fmt"
	"go/types"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/moreiters"
)

func CoreType(T types.Type) types.Type {
	U := T.Underlying()
	if _, ok := U.(*types.Interface); !ok {
		return U
	}

	ts := TypeSetOf(U)
	if ts.Len() == 0 {

		return nil
	}
	seq := ts.UnderlyingTypes()

	U = ts.Term(0).Type().Underlying()
	if moreiters.Every(seq, func(u types.Type) bool { return types.Identical(U, u) }) {

		return U
	}

	var ch *types.Chan
	for u := range seq {
		curr, ok := u.(*types.Chan)
		if !ok {
			return nil
		}
		if ch == nil {
			ch = curr
			continue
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

func Deref(t types.Type) types.Type {
	if ptr, ok := CoreType(t).(*types.Pointer); ok {
		return ptr.Elem()
	}
	return t
}

func MustDeref(t types.Type) types.Type {
	if ptr, ok := CoreType(t).(*types.Pointer); ok {
		return ptr.Elem()
	}
	panic(fmt.Sprintf("%v is not a pointer", t))
}
