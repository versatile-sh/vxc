// Code generated from golang.org/x/tools@v0.53.0/internal/refactor/refactor.go; DO NOT EDIT.

// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package refactor

import (
	"fmt"
	"go/token"
	"go/types"
)

func FreshName(scope *types.Scope, pos token.Pos, preferred string) string {
	return freshName([]*types.Scope{scope}, []token.Pos{pos}, preferred)
}

func freshName(scopes []*types.Scope, poses []token.Pos, preferred string) string {
	newName := preferred
outer:
	for i := 0; ; i++ {
		if i > 0 {
			newName = fmt.Sprintf("%s%d", preferred, i-1)
		}
		for j, pos := range poses {
			if s := scopes[j]; s != nil {
				if _, obj := s.LookupParent(newName, pos); obj != nil {
					continue outer
				}
			}
		}
		return newName
	}
}
