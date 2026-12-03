package ir

import (
	"go/ast"
	"go/types"
)

type lvalue interface {
	store(fn *Function, v Value, source ast.Node)
	load(fn *Function, source ast.Node) Value
	address(fn *Function) Value
	typ() types.Type
}

type address struct {
	addr Value
	expr ast.Expr
}

func (a *address) load(fn *Function, source ast.Node) Value {
	return emitLoad(fn, a.addr, source)
}

func (a *address) store(fn *Function, v Value, source ast.Node) {
	store := emitStore(fn, a.addr, v, source)
	if a.expr != nil {
		emitDebugRef(fn, a.expr, store.Val, false)
	}
}

func (a *address) address(fn *Function) Value {
	if a.expr != nil {
		emitDebugRef(fn, a.expr, a.addr, true)
	}
	return a.addr
}

func (a *address) typ() types.Type {
	return deref(a.addr.Type())
}

type compositeElement struct {
	cv   *CompositeValue
	idx  int
	t    types.Type
	expr ast.Expr
}

func (ce *compositeElement) load(fn *Function, source ast.Node) Value {
	panic("not implemented")
}

func (ce *compositeElement) store(fn *Function, v Value, source ast.Node) {
	v = emitConv(fn, v, ce.t, source)
	ce.cv.Values[ce.idx] = v
	if ce.expr != nil {
		emitDebugRef(fn, ce.expr, v, false)
	}
}

func (ce *compositeElement) address(fn *Function) Value {
	panic("not implemented")
}

func (ce *compositeElement) typ() types.Type {
	return ce.t
}

type element struct {
	m, k Value
	t    types.Type
}

func (e *element) load(fn *Function, source ast.Node) Value {
	l := &MapLookup{
		X:     e.m,
		Index: e.k,
	}
	l.setType(e.t)
	return fn.emit(l, source)
}

func (e *element) store(fn *Function, v Value, source ast.Node) {
	up := &MapUpdate{
		Map:   e.m,
		Key:   e.k,
		Value: emitConv(fn, v, e.t, source),
	}
	fn.emit(up, source)
}

func (e *element) address(fn *Function) Value {
	panic("map elements are not addressable")
}

func (e *element) typ() types.Type {
	return e.t
}

type lazyAddress struct {
	addr func(fn *Function) Value
	t    types.Type
	expr ast.Expr
}

func (l *lazyAddress) load(fn *Function, source ast.Node) Value {
	load := emitLoad(fn, l.addr(fn), source)
	return load
}

func (l *lazyAddress) store(fn *Function, v Value, source ast.Node) {
	store := emitStore(fn, l.addr(fn), v, source)
	if l.expr != nil {
		emitDebugRef(fn, l.expr, store.Val, false)
	}
}

func (l *lazyAddress) address(fn *Function) Value {
	addr := l.addr(fn)
	if l.expr != nil {
		emitDebugRef(fn, l.expr, addr, true)
	}
	return addr
}

func (l *lazyAddress) typ() types.Type { return l.t }

type blank struct{}

func (bl blank) load(fn *Function, source ast.Node) Value {
	panic("blank.load is illegal")
}

func (bl blank) store(fn *Function, v Value, source ast.Node) {
	s := &BlankStore{
		Val: v,
	}
	fn.emit(s, source)
}

func (bl blank) address(fn *Function) Value {
	panic("blank var is not addressable")
}

func (bl blank) typ() types.Type {
	panic("blank.typ is unimplemented")
}
