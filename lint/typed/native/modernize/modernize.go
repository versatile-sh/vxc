// adapted from golang.org/x/tools@v0.53.0/go/analysis/passes/modernize/modernize.go

// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package modernize

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"iter"
	"regexp"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/moreiters"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/packagepath"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/stdlib"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/analysis/analyzerutil"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/refactor"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/typesinternal"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/typesinternal/typeindex"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

//go:embed doc.txt
var doc string

func filesUsingGoVersion(pass *analysis.Pass, version string) iter.Seq[inspector.Cursor] {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	return func(yield func(inspector.Cursor) bool) {
		for curFile := range inspect.Root().Children() {
			file := curFile.Node().(*ast.File)
			if analyzerutil.FileUsesGoVersion(pass, file, version) && !yield(curFile) {
				break
			}
		}
	}
}

func within(pass *analysis.Pass, pkgs ...string) bool {
	path := pass.Pkg.Path()
	return packagepath.MaybeStdPackage(path) &&
		moreiters.Contains(stdlib.Dependencies(pkgs...), path)
}

var (
	builtinAny     = types.Universe.Lookup("any")
	builtinBool    = types.Universe.Lookup("bool")
	builtinFalse   = types.Universe.Lookup("false")
	builtinLen     = types.Universe.Lookup("len")
	builtinMake    = types.Universe.Lookup("make")
	builtinNew     = types.Universe.Lookup("new")
	builtinRecover = types.Universe.Lookup("recover")
	builtinString  = types.Universe.Lookup("string")
	builtinTrue    = types.Universe.Lookup("true")
	byteSliceType  = types.NewSlice(types.Typ[types.Byte])
	errorType      = types.Universe.Lookup("error").Type()
	omitemptyRegex = regexp.MustCompile(`(?:^json| json):"[^"]*(,omitempty)(?:"|,[^"]*")\s?`)
)

func lookup(info *types.Info, cur inspector.Cursor, name string) types.Object {
	scope := typesinternal.EnclosingScope(info, cur)
	_, obj := scope.LookupParent(name, cur.Node().Pos())
	return obj
}

func is[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func cond[T any](cond bool, t, f T) T {
	if cond {
		return t
	}
	return f
}

func isZeroIntConst(info *types.Info, e ast.Expr) bool {
	return isIntLiteral(info, e, 0)
}

func isIntLiteral(info *types.Info, e ast.Expr, n int64) bool {
	return info.Types[e].Value == constant.MakeInt64(n)
}

func isInteger(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsInteger != 0
}

func freshName(info *types.Info, index *typeindex.Index, scope *types.Scope, pos token.Pos, defCur inspector.Cursor, useCur inspector.Cursor, useAfterPos token.Pos, preferredName string) string {
	obj := lookup(info, defCur, preferredName)
	if obj == nil {
		return preferredName
	}
	for use := range index.Uses(obj) {
		if useCur.Contains(use) && use.Node().Pos() >= useAfterPos {
			return refactor.FreshName(scope, pos, preferredName)
		}
	}
	return preferredName
}

func uses(index *typeindex.Index, cur inspector.Cursor, obj types.Object) bool {
	for use := range index.Uses(obj) {
		if cur.Contains(use) {
			return true
		}
	}
	return false
}

func first[T any](x T, _ any) T { return x }

func enclosingFunc(c inspector.Cursor) (inspector.Cursor, bool) {
	return moreiters.First(c.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)))
}

func isIncrementLoop(info *types.Info, loop *ast.ForStmt) *types.Var {
	if assign, ok := loop.Init.(*ast.AssignStmt); ok &&
		assign.Tok == token.DEFINE &&
		len(assign.Rhs) == 1 &&
		isZeroIntConst(info, assign.Rhs[0]) &&
		is[*ast.IncDecStmt](loop.Post) &&
		loop.Post.(*ast.IncDecStmt).Tok == token.INC &&
		astutil.EqualSyntax(loop.Post.(*ast.IncDecStmt).X, assign.Lhs[0]) {
		return info.Defs[assign.Lhs[0].(*ast.Ident)].(*types.Var)
	}
	return nil
}

func isLocal(obj types.Object) bool {
	var depth int
	for scope := obj.Parent(); scope != nil; scope = scope.Parent() {
		depth++
	}
	return depth >= 4
}

func hasCgoType(t types.Type) bool {
	switch t := t.(type) {
	case typesinternal.NamedOrAlias:
		name := t.Obj().Name()
		if strings.HasPrefix(name, "_Ctype_") || strings.HasPrefix(name, "_Cfunc_") {
			return true
		}
		return moreiters.Any(t.TypeArgs().Types(), hasCgoType)
	case *types.Pointer:
		return hasCgoType(t.Elem())
	case *types.Slice:
		return hasCgoType(t.Elem())
	case *types.Array:
		return hasCgoType(t.Elem())
	case *types.Chan:
		return hasCgoType(t.Elem())
	case *types.Map:
		return hasCgoType(t.Key()) || hasCgoType(t.Elem())
	case *types.Struct:
		return moreiters.Any(t.Fields(), func(f *types.Var) bool {
			return hasCgoType(f.Type())
		})
	case *types.Interface:
		return moreiters.Any(t.ExplicitMethods(), func(m *types.Func) bool {
			return hasCgoType(m.Type())
		}) || moreiters.Any(t.EmbeddedTypes(), hasCgoType)
	case *types.Signature:
		return hasCgoType(t.Params()) || hasCgoType(t.Results())
	case *types.Tuple:
		return moreiters.Any(t.Variables(), func(v *types.Var) bool {
			return hasCgoType(v.Type())
		})
	case *types.Union:
		return moreiters.Any(t.Terms(), func(term *types.Term) bool {
			return hasCgoType(term.Type())
		})
	case *types.Basic, *types.TypeParam:
		return false
	default:
		panic(t)
	}
}
