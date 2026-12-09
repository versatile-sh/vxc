// Code generated from golang.org/x/tools@v0.53.0/refactor/satisfy/find.go; DO NOT EDIT.

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package satisfy

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/typeutil"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typeparams"
)

type Constraint struct {
	LHS, RHS types.Type
}

type Finder struct {
	Result    map[Constraint]bool
	msetcache typeutil.MethodSetCache

	info *types.Info
	sig  *types.Signature
}

func (f *Finder) Find(info *types.Info, files []*ast.File) {
	if info.Defs == nil || info.Uses == nil || info.Selections == nil || info.Types == nil {
		panic("Finder.Find: one of info.{Defs,Uses,Selections.Types} is not populated")
	}
	if f.Result == nil {
		f.Result = make(map[Constraint]bool)
	}

	f.info = info
	for _, file := range files {
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				if d.Tok == token.VAR {
					for _, spec := range d.Specs {
						f.valueSpec(spec.(*ast.ValueSpec))
					}
				}

			case *ast.FuncDecl:
				if d.Body != nil {
					if obj := f.info.Defs[d.Name]; obj != nil {
						f.sig, _ = obj.Type().(*types.Signature)
					}
					f.stmt(d.Body)
					f.sig = nil
				}
			}
		}
	}
	f.info = nil
}

var (
	tInvalid     = types.Typ[types.Invalid]
	tUntypedBool = types.Typ[types.UntypedBool]
	tUntypedNil  = types.Typ[types.UntypedNil]
)

func (f *Finder) exprN(e ast.Expr) types.Type {
	typ, _ := f.info.Types[e].Type.(*types.Tuple)
	switch e := e.(type) {
	case *ast.ParenExpr:
		return f.exprN(e.X)

	case *ast.CallExpr:
		if sig := hasUnderlyingTermOf[*types.Signature](f.expr(e.Fun)); sig != nil {
			f.call(sig, e.Args, e.Ellipsis.IsValid())
		}

	case *ast.IndexExpr:
		x := f.expr(e.X)
		if m := hasUnderlyingTermOf[*types.Map](x); m != nil {
			f.assign(f.expr(e.Index), m.Key())
		}

	case *ast.TypeAssertExpr:
		if typ != nil && typ.Len() > 0 {
			f.typeAssert(f.expr(e.X), typ.At(0).Type())
		} else {
			f.expr(e.X)
		}

	case *ast.UnaryExpr:
		f.expr(e.X)

	default:
		panic(e)
	}
	if typ != nil {
		return typ
	}
	return tInvalid
}

func (f *Finder) call(sig *types.Signature, args []ast.Expr, dots bool) {
	if len(args) == 0 {
		return
	}

	if dots {
		for i, arg := range args {
			f.assign(sig.Params().At(i).Type(), f.expr(arg))
		}
		return
	}

	argtypes := f.argTypes(args)

	if !sig.Variadic() {
		for i, argtype := range argtypes {
			f.assign(sig.Params().At(i).Type(), argtype)
		}
	} else {
		nnormals := sig.Params().Len() - 1
		for i, argtype := range argtypes[:nnormals] {
			f.assign(sig.Params().At(i).Type(), argtype)
		}
		tElem := sig.Params().At(nnormals).Type().(*types.Slice).Elem()
		for i := nnormals; i < len(argtypes); i++ {
			f.assign(tElem, argtypes[i])
		}
	}
}

func (f *Finder) builtin(obj *types.Builtin, sig *types.Signature, args []ast.Expr, dots bool) {
	switch obj.Name() {
	case "make", "new":
		for i, arg := range args {
			if i == 0 && f.info.Types[arg].IsType() {
				continue
			}
			f.expr(arg)
		}

	case "append":
		if dots {
			f.expr(args[0])
			f.expr(args[1])
		} else {
			argtypes := f.argTypes(args)
			if s := hasUnderlyingTermOf[*types.Slice](argtypes[0]); s != nil {
				for _, argtype := range argtypes[1:] {
					f.assign(s.Elem(), argtype)
				}
			}
		}

	case "delete":
		argtypes := f.argTypes(args)
		if len(argtypes) == 2 {
			if m := hasUnderlyingTermOf[*types.Map](argtypes[0]); m != nil {
				f.assign(m.Key(), argtypes[1])
			}
		}

	default:
		f.call(sig, args, dots)
	}
}

func (f *Finder) argTypes(args []ast.Expr) []types.Type {
	var argtypes []types.Type
	if len(args) == 1 {
		if tuple, ok := f.info.Types[args[0]].Type.(*types.Tuple); ok {
			f.expr(args[0])
			for v := range tuple.Variables() {
				argtypes = append(argtypes, v.Type())
			}
			return argtypes
		}
	}
	for _, arg := range args {
		argtypes = append(argtypes, f.expr(arg))
	}
	return argtypes
}

func (f *Finder) extract(tuple types.Type, i int) types.Type {
	if tuple, ok := tuple.(*types.Tuple); ok && i < tuple.Len() {
		return tuple.At(i).Type()
	}
	return tInvalid
}

func (f *Finder) valueSpec(spec *ast.ValueSpec) {
	var T types.Type
	if spec.Type != nil {
		T = f.info.Types[spec.Type].Type
	}
	switch len(spec.Values) {
	case len(spec.Names):
		for _, value := range spec.Values {
			v := f.expr(value)
			if T != nil {
				f.assign(T, v)
			}
		}

	case 1:
		tuple := f.exprN(spec.Values[0])
		for i := range spec.Names {
			if T != nil {
				f.assign(T, f.extract(tuple, i))
			}
		}
	}
}

func (f *Finder) assign(lhs, rhs types.Type) {
	if types.Identical(lhs, rhs) {
		return
	}
	if !types.IsInterface(lhs) {
		return
	}

	if f.msetcache.MethodSet(lhs).Len() == 0 {
		return
	}
	if f.msetcache.MethodSet(rhs).Len() == 0 {
		return
	}
	f.Result[Constraint{lhs, rhs}] = true
}

func (f *Finder) typeAssert(I, T types.Type) {

	if types.AssignableTo(T, I) {
		f.assign(I, T)
	}
}

func (f *Finder) compare(x, y types.Type) {
	if types.AssignableTo(x, y) {
		f.assign(y, x)
	} else if types.AssignableTo(y, x) {
		f.assign(x, y)
	}
}

func (f *Finder) expr(e ast.Expr) types.Type {
	tv := f.info.Types[e]
	if tv.Value != nil {
		return tv.Type
	}

	switch e := e.(type) {
	case *ast.BadExpr, *ast.BasicLit:

	case *ast.Ident:
		if obj, ok := f.info.Uses[e]; ok {
			return obj.Type()
		}
		if e.Name == "_" {
			return tInvalid
		}
		return tInvalid

	case *ast.Ellipsis:
		if e.Elt != nil {
			f.expr(e.Elt)
		}

	case *ast.FuncLit:
		saved := f.sig
		f.sig, _ = tv.Type.(*types.Signature)
		f.stmt(e.Body)
		f.sig = saved

	case *ast.CompositeLit:
		for under := range typeparams.TypeSetOf(typeparams.Deref(tv.Type)).UnderlyingTypes() {
			switch T := under.(type) {
			case *types.Struct:
				for i, elem := range e.Elts {
					if kv, ok := elem.(*ast.KeyValueExpr); ok {
						id, ok := kv.Key.(*ast.Ident)
						if !ok || f.info.Uses[id] == nil {
							f.expr(kv.Value)
							continue

						}
						f.assign(f.info.Uses[id].Type(), f.expr(kv.Value))
					} else {
						f.assign(T.Field(i).Type(), f.expr(elem))
					}
				}

			case *types.Map:
				for _, elem := range e.Elts {
					elem := elem.(*ast.KeyValueExpr)
					f.assign(T.Key(), f.expr(elem.Key))
					f.assign(T.Elem(), f.expr(elem.Value))
				}

			case *types.Array, *types.Slice:
				tElem := T.(interface{ Elem() types.Type }).Elem()
				for _, elem := range e.Elts {
					if kv, ok := elem.(*ast.KeyValueExpr); ok {
						f.assign(tElem, f.expr(kv.Value))
					} else {
						f.assign(tElem, f.expr(elem))
					}
				}
			case *types.Basic:
				if T.Kind() == types.Invalid {
					for _, elem := range e.Elts {
						if kv, ok := elem.(*ast.KeyValueExpr); ok {
							f.expr(kv.Key)
							f.expr(kv.Value)
						} else {
							f.expr(elem)
						}
					}
					continue
				}
				panic(fmt.Sprintf("unexpected composite literal type %T: %v", tv.Type, tv.Type.String()))
			default:
				panic(fmt.Sprintf("unexpected composite literal type %T: %v", tv.Type, tv.Type.String()))
			}
		}

	case *ast.ParenExpr:
		f.expr(e.X)

	case *ast.SelectorExpr:
		if seln, ok := f.info.Selections[e]; ok {
			if seln.Kind() != types.MethodExpr {
				f.expr(e.X)
			}
		} else {
			if obj, ok := f.info.Uses[e.Sel]; ok {
				return obj.Type()
			}
			return tInvalid
		}

	case *ast.IndexExpr:
		if instance(f.info, e.X) {
		} else {
			x := f.expr(e.X)
			i := f.expr(e.Index)
			if m := hasUnderlyingTermOf[*types.Map](x); m != nil {
				f.assign(m.Key(), i)
			}
		}

	case *ast.IndexListExpr:

	case *ast.SliceExpr:
		f.expr(e.X)
		if e.Low != nil {
			f.expr(e.Low)
		}
		if e.High != nil {
			f.expr(e.High)
		}
		if e.Max != nil {
			f.expr(e.Max)
		}

	case *ast.TypeAssertExpr:
		x := f.expr(e.X)
		f.typeAssert(x, f.info.Types[e.Type].Type)

	case *ast.CallExpr:
		if tvFun := f.info.Types[e.Fun]; tvFun.IsType() {
			arg0 := f.expr(e.Args[0])
			f.assign(tvFun.Type, arg0)
		} else {

			if s, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr); ok {
				if obj, ok := f.info.Uses[s.Sel].(*types.Builtin); ok && obj.Pkg().Path() == "unsafe" {
					sig := f.info.Types[e.Fun].Type.(*types.Signature)
					f.call(sig, e.Args, e.Ellipsis.IsValid())
					return tv.Type
				}
			}

			if id, ok := ast.Unparen(e.Fun).(*ast.Ident); ok {
				if obj, ok := f.info.Uses[id].(*types.Builtin); ok {
					sig := f.info.Types[id].Type.(*types.Signature)
					f.builtin(obj, sig, e.Args, e.Ellipsis.IsValid())
					return tv.Type
				}
			}

			if sig := hasUnderlyingTermOf[*types.Signature](f.expr(e.Fun)); sig != nil {
				f.call(sig, e.Args, e.Ellipsis.IsValid())
			}
		}

	case *ast.StarExpr:
		f.expr(e.X)

	case *ast.UnaryExpr:
		f.expr(e.X)

	case *ast.BinaryExpr:
		x := f.expr(e.X)
		y := f.expr(e.Y)
		if e.Op == token.EQL || e.Op == token.NEQ {
			f.compare(x, y)
		}

	case *ast.KeyValueExpr:
		f.expr(e.Key)
		f.expr(e.Value)

	case *ast.ArrayType,
		*ast.StructType,
		*ast.FuncType,
		*ast.InterfaceType,
		*ast.MapType,
		*ast.ChanType:
		panic(e)
	}

	if tv.Type == nil {
		panic(fmt.Sprintf("no type for %T", e))
	}

	return tv.Type
}

func (f *Finder) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.BadStmt,
		*ast.EmptyStmt,
		*ast.BranchStmt:

	case *ast.DeclStmt:
		d := s.Decl.(*ast.GenDecl)
		if d.Tok == token.VAR {
			for _, spec := range d.Specs {
				f.valueSpec(spec.(*ast.ValueSpec))
			}
		}

	case *ast.LabeledStmt:
		f.stmt(s.Stmt)

	case *ast.ExprStmt:
		f.expr(s.X)

	case *ast.SendStmt:
		ch := f.expr(s.Chan)
		val := f.expr(s.Value)
		if c := hasUnderlyingTermOf[*types.Chan](ch); c != nil {
			f.assign(c.Elem(), val)
		}

	case *ast.IncDecStmt:
		f.expr(s.X)

	case *ast.AssignStmt:
		switch s.Tok {
		case token.ASSIGN, token.DEFINE:
			var rhsTuple types.Type
			if len(s.Lhs) != len(s.Rhs) {
				rhsTuple = f.exprN(s.Rhs[0])
			}
			for i := range s.Lhs {
				var lhs, rhs types.Type
				if rhsTuple == nil {
					rhs = f.expr(s.Rhs[i])
				} else {
					rhs = f.extract(rhsTuple, i)
				}

				if id, ok := s.Lhs[i].(*ast.Ident); ok {
					if id.Name != "_" {
						if obj, ok := f.info.Defs[id]; ok {
							lhs = obj.Type()
						}
					}
				}
				if lhs == nil {
					lhs = f.expr(s.Lhs[i])
				}
				f.assign(lhs, rhs)
			}

		default:
			f.expr(s.Lhs[0])
			f.expr(s.Rhs[0])
		}

	case *ast.GoStmt:
		f.expr(s.Call)

	case *ast.DeferStmt:
		f.expr(s.Call)

	case *ast.ReturnStmt:
		if f.sig == nil {
			for _, result := range s.Results {
				f.expr(result)
			}
			break
		}
		formals := f.sig.Results()
		switch len(s.Results) {
		case formals.Len():
			for i, result := range s.Results {
				f.assign(formals.At(i).Type(), f.expr(result))
			}

		case 1:
			tuple := f.exprN(s.Results[0])
			for i := 0; i < formals.Len(); i++ {
				f.assign(formals.At(i).Type(), f.extract(tuple, i))
			}
		}

	case *ast.SelectStmt:
		f.stmt(s.Body)

	case *ast.BlockStmt:
		for _, s := range s.List {
			f.stmt(s)
		}

	case *ast.IfStmt:
		if s.Init != nil {
			f.stmt(s.Init)
		}
		f.expr(s.Cond)
		f.stmt(s.Body)
		if s.Else != nil {
			f.stmt(s.Else)
		}

	case *ast.SwitchStmt:
		if s.Init != nil {
			f.stmt(s.Init)
		}
		var tag types.Type = tUntypedBool
		if s.Tag != nil {
			tag = f.expr(s.Tag)
		}
		for _, cc := range s.Body.List {
			cc := cc.(*ast.CaseClause)
			for _, cond := range cc.List {
				f.compare(tag, f.info.Types[cond].Type)
			}
			for _, s := range cc.Body {
				f.stmt(s)
			}
		}

	case *ast.TypeSwitchStmt:
		if s.Init != nil {
			f.stmt(s.Init)
		}
		var I types.Type
		switch ass := s.Assign.(type) {
		case *ast.ExprStmt:
			I = f.expr(ast.Unparen(ass.X).(*ast.TypeAssertExpr).X)
		case *ast.AssignStmt:
			I = f.expr(ast.Unparen(ass.Rhs[0]).(*ast.TypeAssertExpr).X)
		}
		for _, cc := range s.Body.List {
			cc := cc.(*ast.CaseClause)
			for _, cond := range cc.List {
				tCase := f.info.Types[cond].Type
				if tCase != tUntypedNil {
					f.typeAssert(I, tCase)
				}
			}
			for _, s := range cc.Body {
				f.stmt(s)
			}
		}

	case *ast.CommClause:
		if s.Comm != nil {
			f.stmt(s.Comm)
		}
		for _, s := range s.Body {
			f.stmt(s)
		}

	case *ast.ForStmt:
		if s.Init != nil {
			f.stmt(s.Init)
		}
		if s.Cond != nil {
			f.expr(s.Cond)
		}
		if s.Post != nil {
			f.stmt(s.Post)
		}
		f.stmt(s.Body)

	case *ast.RangeStmt:
		x := f.expr(s.X)
		if s.Tok == token.ASSIGN {
			if s.Key != nil {
				k := f.expr(s.Key)
				for under := range typeparams.TypeSetOf(x).UnderlyingTypes() {
					switch term := under.(type) {
					case *types.Chan:
						f.assign(k, term.Elem())
					case *types.Map:
						f.assign(k, term.Key())
					}
				}
			}
			if s.Value != nil {
				val := f.expr(s.Value)
				for under := range typeparams.TypeSetOf(x).UnderlyingTypes() {
					switch term := under.(type) {
					case *types.Pointer:
						for under := range typeparams.TypeSetOf(term.Elem()).UnderlyingTypes() {
							if array, ok := under.(*types.Array); ok {
								f.assign(val, array.Elem())
							}
						}
					case *types.Array:
						f.assign(val, term.Elem())
					case *types.Map:
						f.assign(val, term.Elem())
					case *types.Slice:
						f.assign(val, term.Elem())
					}
				}
			}
		}
		f.stmt(s.Body)

	default:
		panic(s)
	}
}

func instance(info *types.Info, expr ast.Expr) bool {
	var id *ast.Ident
	switch x := expr.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return false
	}
	_, ok := info.Instances[id]
	return ok
}

func hasUnderlyingTermOf[T types.Type](t types.Type) T {
	for under := range typeparams.TypeSetOf(t).UnderlyingTypes() {
		if under, ok := under.(T); ok {
			return under
		}
	}
	return *new(T)
}
