// Code generated from golang.org/x/tools@v0.53.0/go/types/typeutil/callee.go; DO NOT EDIT.

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package typeutil

import (
	"go/ast"
	"go/types"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typesinternal"
)

func Callee(info *types.Info, call *ast.CallExpr) types.Object {
	return typesinternal.Callee(info, call)
}

func StaticCallee(info *types.Info, call *ast.CallExpr) *types.Func {
	return typesinternal.StaticCallee(info, call)
}
