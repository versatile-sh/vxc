package ir

import (
	"fmt"
	"go/types"
	"slices"
	"sync"
)

type generic struct {
	instancesMu sync.Mutex
	instances   map[*typeList]*Function
}

func (f *Function) instance(rtargs, targs []types.Type, b *builder) *Function {
	key := f.Prog.canon.List(slices.Concat(rtargs, targs))

	gen := f.generic

	gen.instancesMu.Lock()
	defer gen.instancesMu.Unlock()
	inst, ok := gen.instances[key]
	if !ok {
		inst = createInstance(f, rtargs, targs)
		inst.buildshared = b.shared()
		b.enqueue(inst)

		if gen.instances == nil {
			gen.instances = make(map[*typeList]*Function)
		}
		gen.instances[key] = inst
	} else {
		b.waitForSharedFunction(inst)
	}
	return inst
}

func createInstance(fn *Function, rtargs, targs []types.Type) *Function {
	prog := fn.Prog

	var sig *types.Signature
	var obj *types.Func
	if recv := fn.Signature.Recv(); recv != nil {
		if len(rtargs) > 0 {
			obj = prog.canon.instantiateMethod(fn.object, rtargs, prog.ctxt)
		} else {
			obj = fn.object
		}
		if len(targs) > 0 {
			instSig, err := types.Instantiate(prog.ctxt, obj.Signature(), targs, false)
			if err != nil {
				panic(err)
			}
			instance, ok := instSig.(*types.Signature)
			if !ok {
				panic("Instantiate of a Signature returned a non-signature")
			}
			sig = instance
		} else {
			sig = obj.Signature()
		}
	} else {
		instSig, err := types.Instantiate(prog.ctxt, fn.Signature, targs, false)
		if err != nil {
			panic(err)
		}
		instance, ok := instSig.(*types.Signature)
		if !ok {
			panic("Instantiate of a Signature returned a non-signature")
		}
		obj = fn.object
		sig = prog.canon.Type(instance).(*types.Signature)
	}

	var (
		synthetic string
		subst     *subster
		build     buildFunc
	)
	if prog.mode&InstantiateGenerics != 0 && !prog.isParameterized(slices.Concat(rtargs, targs)...) {
		synthetic = fmt.Sprintf("instance of %s", fn.Name())
		if fn.syntax != nil {
			subst = makeSubster(prog.ctxt, obj, fn.recvtypeparams, rtargs, fn.typeparams, targs)
			build = (*builder).buildFromSyntax
		} else {
			build = (*builder).buildParamsOnly
		}
	} else {
		synthetic = fmt.Sprintf("instantiation wrapper of %s", fn.Name())
		build = (*builder).buildInstantiationWrapper
	}

	name := fn.Name()
	if len(targs) > 0 {
		name = fmt.Sprintf("%s%s", name, targstr(targs))
	}

	ret := &Function{
		name:           name,
		object:         obj,
		Signature:      sig,
		Synthetic:      synthetic,
		syntax:         fn.syntax,
		info:           fn.info,
		goversion:      fn.goversion,
		build:          build,
		topLevelOrigin: fn,
		pos:            obj.Pos(),
		Pkg:            nil,
		Prog:           fn.Prog,
		recvtypeparams: fn.recvtypeparams,
		recvtypeargs:   rtargs,
		typeparams:     fn.typeparams,
		typeargs:       targs,
		subst:          subst,
	}
	return ret
}

func (prog *Program) isParameterized(ts ...types.Type) bool {
	prog.hasParamsMu.Lock()
	defer prog.hasParamsMu.Unlock()

	return slices.ContainsFunc(ts, prog.hasParams.Has)
}
