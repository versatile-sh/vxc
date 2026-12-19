// Code generated from golang.org/x/tools@v0.53.0/internal/cursorutil/util.go; DO NOT EDIT.

// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cursorutil

import (
	"go/ast"

	"golang.org/x/tools/go/ast/inspector"
)

func EnclosingFile(cur inspector.Cursor) inspector.Cursor {

	for cur := range cur.Enclosing((*ast.File)(nil)) {
		return cur
	}
	panic("unreachable")
}

func FirstEnclosing[N ast.Node](cur inspector.Cursor) (N, inspector.Cursor) {
	var typ N
	for cur := range cur.Enclosing(typ) {
		return cur.Node().(N), cur
	}
	return typ, inspector.Cursor{}
}
