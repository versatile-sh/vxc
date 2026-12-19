// Code generated from golang.org/x/tools@v0.53.0/internal/refactor/inline/util.go; DO NOT EDIT.

// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package inline

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typeparams"
)

func is[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func btoi(b bool) int {
	if b {
		return 1
	} else {
		return 0
	}
}

func offsetOf(fset *token.FileSet, pos token.Pos) int {
	return fset.PositionFor(pos, false).Offset
}

func objectKind(obj types.Object) string {
	return strings.TrimPrefix(strings.ToLower(reflect.TypeOf(obj).String()), "*types.")
}

func within(pos token.Pos, n ast.Node) bool {
	return n.Pos() <= pos && pos < n.End()
}

func trivialConversion(fromValue constant.Value, from, to types.Type) bool {
	if fromValue != nil {
		var defaultType types.Type
		switch fromValue.Kind() {
		case constant.Bool:
			defaultType = types.Typ[types.Bool]
		case constant.String:
			defaultType = types.Typ[types.String]
		case constant.Int:
			defaultType = types.Typ[types.Int]
		case constant.Float:
			defaultType = types.Typ[types.Float64]
		case constant.Complex:
			defaultType = types.Typ[types.Complex128]
		default:
			return false
		}
		return types.Identical(defaultType, to)
	}
	return types.Identical(from, to)
}

// isInferredCompLit reports whether e is a CompositeLit without an
// explicit type. Such expressions cannot be moved to an arbitrary context.
func isInferredCompLit(e ast.Expr) bool {
	lit, ok := e.(*ast.CompositeLit)
	return ok && lit.Type == nil
}

// explicitType returns syntax for x with its implicit type T made
// explicit. isPtr indicates whether the type denoted by T is a pointer.
//
// If x is an inferred composite literal {...}, the result is T{...},
// or &E{...} if T is *E, or, if T is some other pointer type (e.g. a
// named pointer type), the conversion T({...}).
// Otherwise the result is the conversion T(x).
//
// The result shares structure with T and x.
func explicitType(T ast.Expr, isPtr bool, x ast.Expr) ast.Expr {
	if lit, ok := x.(*ast.CompositeLit); ok && lit.Type == nil {
		T := ast.Unparen(T) // (T){...} is not valid
		if !isPtr {
			lit = new(*lit) // shallow copy
			lit.Type = T
			return lit // T{...}
		}
		if star, ok := T.(*ast.StarExpr); ok {
			lit = new(*lit) // shallow copy
			lit.Type = star.X
			return &ast.UnaryExpr{Op: token.AND, X: lit} // &E{...}
		}
	}
	return convert(T, x) // T(x)
}

func checkInfoFields(info *types.Info) {
	assert(info.Defs != nil, "types.Info.Defs is nil")
	assert(info.Implicits != nil, "types.Info.Implicits is nil")
	assert(info.Scopes != nil, "types.Info.Scopes is nil")
	assert(info.Selections != nil, "types.Info.Selections is nil")
	assert(info.Types != nil, "types.Info.Types is nil")
	assert(info.Uses != nil, "types.Info.Uses is nil")
	assert(info.FileVersions != nil, "types.Info.FileVersions is nil")
}

func intersects[K comparable, T1, T2 any](x map[K]T1, y map[K]T2) bool {
	if len(x) > len(y) {
		return intersects(y, x)
	}
	for k := range x {
		if _, ok := y[k]; ok {
			return true
		}
	}
	return false
}

func convert(T, x ast.Expr) *ast.CallExpr {

	if ch, ok := T.(*ast.ChanType); ok && ch.Dir == ast.RECV {
		T = &ast.ParenExpr{X: T}
	}
	return &ast.CallExpr{
		Fun:  T,
		Args: []ast.Expr{ast.Unparen(x)},
	}
}

func isPointer(t types.Type) bool {
	return is[*types.Pointer](typeparams.CoreType(t))
}

func indirectSelection(seln *types.Selection) bool {

	if seln.Kind() == types.MethodVal {
		tArg, indirect := effectiveReceiver(seln)
		if indirect {
			return true
		}

		tParam := seln.Obj().Type().Underlying().(*types.Signature).Recv().Type()
		return isPointer(tArg) && !isPointer(tParam)
	}

	return seln.Indirect()
}

func effectiveReceiver(seln *types.Selection) (types.Type, bool) {
	assert(seln.Kind() == types.MethodVal, "not MethodVal")
	t := seln.Recv()
	indices := seln.Index()
	indirect := false
	for _, index := range indices[:len(indices)-1] {
		if isPointer(t) {
			indirect = true
			t = typeparams.MustDeref(t)
		}
		t = typeparams.CoreType(t).(*types.Struct).Field(index).Type()
	}
	return t, indirect
}
