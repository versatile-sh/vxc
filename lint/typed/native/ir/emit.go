package ir

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/exp/typeparams"
)

func emitAlloc(f *Function, typ types.Type, source ast.Node, comment string) *Alloc {
	v := &Alloc{}
	v.comment = comment
	v.setType(types.NewPointer(typ))
	f.emit(v, source)
	return v
}

func emitNew(f *Function, typ types.Type, source ast.Node, comment string) *Alloc {
	alloc := emitAlloc(f, typ, source, comment)
	alloc.Heap = true
	return alloc
}

func emitLocal(f *Function, t types.Type, source ast.Node, comment string) *Alloc {
	local := emitAlloc(f, t, source, comment)
	f.Locals = append(f.Locals, local)
	return local
}

func emitLocalVar(f *Function, v *types.Var, source ast.Node) *Alloc {
	alloc := emitLocal(f, f.typ(v.Type()), source, v.Name())
	f.vars[v] = alloc
	return alloc
}

func emitLoad(f *Function, addr Value, source ast.Node) *Load {
	v := &Load{X: addr}
	v.setType(deref(addr.Type()))
	f.emit(v, source)
	return v
}

func emitRecv(f *Function, ch Value, commaOk bool, typ types.Type, source ast.Node) Value {
	recv := &Recv{
		Chan:    ch,
		CommaOk: commaOk,
	}
	recv.setType(typ)
	return f.emit(recv, source)
}

func emitDebugRef(f *Function, e ast.Expr, v Value, isAddr bool) {
	ref := makeDebugRef(f, e, v, isAddr)
	if ref == nil {
		return
	}
	f.emit(ref, nil)
}

func makeDebugRef(f *Function, e ast.Expr, v Value, isAddr bool) *debugRef {
	if !f.debugInfo() {
		return nil
	}
	if v == nil || e == nil {
		panic("nil")
	}
	var obj types.Object
	e = ast.Unparen(e)
	if id, ok := e.(*ast.Ident); ok {
		if isBlankIdent(id) {
			return nil
		}
		obj = f.objectOf(id)
		switch obj.(type) {
		case *types.Nil, *types.Const, *types.Builtin:
			return nil
		}
	}
	return &debugRef{
		X:      v,
		Expr:   e,
		IsAddr: isAddr,
		object: obj,
	}
}

func emitArith(f *Function, op token.Token, x, y Value, t types.Type, source ast.Node) Value {
	switch op {
	case token.SHL, token.SHR:
		x = emitConv(f, x, t, source)
		if b, ok := y.Type().Underlying().(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
			y = emitConv(f, y, types.Typ[types.Uint], source)
		}

	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM, token.AND, token.OR, token.XOR, token.AND_NOT:
		x = emitConv(f, x, t, source)
		y = emitConv(f, y, t, source)

	default:
		panic("illegal op in emitArith: " + op.String())

	}
	v := &BinOp{
		Op: op,
		X:  x,
		Y:  y,
	}
	v.setType(t)
	return f.emit(v, source)
}

func emitCompare(f *Function, op token.Token, x, y Value, source ast.Node) Value {
	xt := x.Type().Underlying()
	yt := y.Type().Underlying()

	if x, ok := x.(*Const); ok && op == token.EQL && x.Value != nil && x.Value.Kind() == constant.Bool && constant.BoolVal(x.Value) {
		if yt, ok := yt.(*types.Basic); ok && yt.Info()&types.IsBoolean != 0 {
			return y
		}
	}

	if types.Identical(xt, yt) {
	} else if _, ok := xt.(*types.Interface); ok && !typeparams.IsTypeParam(x.Type()) {
		y = emitConv(f, y, x.Type(), source)
	} else if _, ok := yt.(*types.Interface); ok && !typeparams.IsTypeParam(y.Type()) {
		x = emitConv(f, x, y.Type(), source)
	} else if _, ok := x.(*Const); ok {
		x = emitConv(f, x, y.Type(), source)
	} else if _, ok := y.(*Const); ok {
		y = emitConv(f, y, x.Type(), source)
	}

	v := &BinOp{
		Op: op,
		X:  x,
		Y:  y,
	}
	v.setType(tBool)
	return f.emit(v, source)
}

func isValuePreserving(utSrc, utDst types.Type) bool {
	if types.IdenticalIgnoreTags(utDst, utSrc) {
		return true
	}

	switch utDst.(type) {
	case *types.Chan:
		_, ok := utSrc.(*types.Chan)
		return ok

	case *types.Pointer:
		_, ok := utSrc.(*types.Pointer)
		return ok
	}
	return false
}

func emitConv(f *Function, val Value, tDst types.Type, source ast.Node) Value {
	tSrc := val.Type()

	if types.Identical(tSrc, tDst) {
		return val
	}

	utDst := tDst.Underlying()
	utSrc := tSrc.Underlying()

	if isNonTypeParamInterface(tDst) {
		if isValuePreserving(utSrc, utDst) {
			c := &ChangeType{X: val}
			c.setType(tDst)
			return f.emit(c, source)
		}

		if isNonTypeParamInterface(tSrc) {
			c := &ChangeInterface{X: val}
			c.setType(tDst)
			return f.emit(c, source)
		}

		if utSrc == tUntypedNil {
			return zeroConst(tDst, source)
		}

		if t, ok := utSrc.(*types.Basic); ok && t.Info()&types.IsUntyped != 0 {
			val = emitConv(f, val, types.Default(utSrc), source)
		}

		t := val.Type()
		if !f.Prog.isParameterized(t) {
			addMakeInterfaceType(f.Prog, t)
		}

		mi := &MakeInterface{X: val}
		mi.setType(tDst)
		return f.emit(mi, source)
	}

	type conversionCase uint8
	const (
		changeType conversionCase = 1 << iota
		sliceToArray
		sliceToArrayPtr
		sliceTo0Array
		sliceTo0ArrayPtr
		convert
	)
	classify := func(s, d types.Type) conversionCase {
		if isValuePreserving(s, d) {
			return changeType
		}

		if slice, ok := s.(*types.Slice); ok {
			var arr *types.Array
			var ptr bool
			switch d := d.(type) {
			case *types.Array:
				arr = d
			case *types.Pointer:
				arr, _ = d.Elem().Underlying().(*types.Array)
				ptr = true
			}
			if arr != nil && types.Identical(slice.Elem(), arr.Elem()) {
				if arr.Len() == 0 {
					if ptr {
						return sliceTo0ArrayPtr
					} else {
						return sliceTo0Array
					}
				}
				if ptr {
					return sliceToArrayPtr
				} else {
					return sliceToArray
				}
			}
		}

		if !isBasic(s) && !isBasic(d) {
			panic(fmt.Sprintf("in %s: cannot convert term %s (%s [within %s]) to type %s [within %s]", f, val, val.Type(), s, tDst, d))
		}
		return convert
	}

	var classifications conversionCase
	underIs(utSrc, func(us types.Type) bool {
		return underIs(utDst, func(ud types.Type) bool {
			if us != nil && ud != nil {
				classifications |= classify(us, ud)
			}
			return classifications != 0
		})
	})
	if classifications == 0 {
		panic(fmt.Sprintf("in %s: cannot convert %s (%s) to %s", f, val, val.Type(), tDst))
	}

	if c, ok := val.(*Const); ok {
		if isBasic(utDst) {
			return NewConst(c.Value, tDst, source)
		}
		const mayPanic = sliceToArray | sliceToArrayPtr
		if c.Value == nil && classifications&mayPanic == 0 {
			return NewConst(nil, tDst, source)
		}

	}

	switch classifications {
	case changeType:
		c := &ChangeType{X: val}
		c.setType(tDst)
		return f.emit(c, source)

	case sliceToArrayPtr, sliceTo0ArrayPtr:
		c := &SliceToArrayPointer{X: val}
		c.setType(tDst)
		return f.emit(c, source)

	case sliceToArray:
		p := &SliceToArray{X: val}
		p.setType(tDst)
		return f.emit(p, source)

	case sliceTo0Array:
		return zeroConst(tDst, source)

	case convert:
		c := &Convert{X: val}
		c.setType(tDst)
		return f.emit(c, source)

	default:
		c := &MultiConvert{X: val, from: tSrc, to: tDst}
		c.setType(tDst)
		return f.emit(c, source)
	}
}

func emitTypeCoercion(f *Function, v Value, typ types.Type, source ast.Node) Value {
	if types.Identical(v.Type(), typ) {
		return v
	}
	c := &ChangeType{
		X: v,
	}
	c.setType(typ)
	f.emit(c, source)
	return c
}

func emitStore(f *Function, addr, val Value, source ast.Node) *Store {
	typ := deref(addr.Type())
	s := &Store{
		Addr: addr,
		Val:  emitConv(f, val, typ, source),
	}
	f.emit(s, source)
	return s
}

func emitJump(f *Function, target *BasicBlock, source ast.Node) *Jump {
	b := f.currentBlock
	j := new(Jump)
	b.emit(j, source)
	addEdge(b, target)
	f.currentBlock = nil
	return j
}

func emitIf(f *Function, cond Value, tblock, fblock *BasicBlock, source ast.Node) *If {
	b := f.currentBlock
	stmt := &If{Cond: cond}
	b.emit(stmt, source)
	addEdge(b, tblock)
	addEdge(b, fblock)
	f.currentBlock = nil
	return stmt
}

func emitExtract(f *Function, tuple Value, index int, source ast.Node) Value {
	e := &Extract{Tuple: tuple, Index: index}
	e.setType(tuple.Type().(*types.Tuple).At(index).Type())
	return f.emit(e, source)
}

func emitTypeAssert(f *Function, x Value, t types.Type, source ast.Node) Value {
	a := &TypeAssert{X: x, AssertedType: t}
	a.setType(t)
	return f.emit(a, source)
}

func emitTypeTest(f *Function, x Value, t types.Type, source ast.Node) Value {
	a := &TypeAssert{
		X:            x,
		AssertedType: t,
		CommaOk:      true,
	}
	a.setType(types.NewTuple(
		newVar("value", t),
		varOk,
	))
	return f.emit(a, source)
}

func emitTailCall(f *Function, call *Call, source ast.Node) {
	tresults := f.Signature.Results()
	nr := tresults.Len()
	if nr == 1 {
		call.typ = tresults.At(0).Type()
	} else {
		call.typ = tresults
	}
	tuple := emitCall(f, call, source)
	var ret Return
	switch nr {
	case 0:
	case 1:
		ret.Results = []Value{tuple}
	default:
		for i := range nr {
			v := emitExtract(f, tuple, i, source)
			ret.Results = append(ret.Results, v)
		}
	}

	f.emit(&ret, source)
	f.currentBlock = nil
}

func emitCall(fn *Function, call *Call, source ast.Node) Value {
	res := fn.emit(call, source)

	callee := call.Call.StaticCallee()
	if callee != nil &&
		callee.object != nil &&
		fn.Prog.noReturn != nil &&
		fn.Prog.noReturn(callee.object) {
		fn.emit(&Panic{
			X: emitConv(fn, vNoReturn, tEface, source),
		}, source)
		fn.currentBlock = fn.newBasicBlock("unreachable")
	}

	return res
}

func emitImplicitSelections(f *Function, v Value, indices []int, source ast.Node) Value {
	for _, index := range indices {
		if isPointerCore(v.Type()) {
			fld := fieldOf(deref(v.Type()), index)
			instr := &FieldAddr{
				X:     v,
				Field: index,
			}
			instr.setType(types.NewPointer(fld.Type()))
			v = f.emit(instr, source)
			if isPointerCore(fld.Type()) {
				v = emitLoad(f, v, source)
			}
		} else {
			fld := fieldOf(v.Type(), index)
			instr := &Field{
				X:     v,
				Field: index,
			}
			instr.setType(fld.Type())
			v = f.emit(instr, source)
		}
	}
	return v
}

func emitFieldSelection(f *Function, v Value, index int, wantAddr bool, id *ast.Ident) Value {
	if isPointerCore(v.Type()) {
		fld := fieldOf(deref(v.Type()), index)
		instr := &FieldAddr{
			X:     v,
			Field: index,
		}
		instr.setSource(id)
		instr.setType(types.NewPointer(fld.Type()))
		v = f.emit(instr, id)
		if !wantAddr {
			v = emitLoad(f, v, id)
		}
	} else {
		fld := fieldOf(v.Type(), index)
		instr := &Field{
			X:     v,
			Field: index,
		}
		instr.setSource(id)
		instr.setType(fld.Type())
		v = f.emit(instr, id)
	}
	emitDebugRef(f, id, v, wantAddr)
	return v
}

func createRecoverBlock(f *Function) {
	if f.Recover != nil {
		return
	}
	saved := f.currentBlock

	f.Recover = f.newBasicBlock("recover")
	f.currentBlock = f.Recover

	var results []Value
	for _, nr := range f.results {
		results = append(results, emitLoad(f, nr, nr.source))
	}

	f.emit(&Return{Results: results}, nil)

	f.currentBlock = saved
}
