package unparam

import (
	"go/ast"
	"go/types"
	"reflect"
	"sync"
	"unsafe"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

func (c *checker) allFunctions() map[*ssa.Function]bool {
	seen := map[*ssa.Function]bool{}
	var function func(fn *ssa.Function)
	function = func(fn *ssa.Function) {
		if seen[fn] {
			return
		}
		seen[fn] = true
		var buf [10]*ssa.Value
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				for _, op := range instr.Operands(buf[:0]) {
					if fn, ok := (*op).(*ssa.Function); ok {
						function(fn)
					}
				}
			}
		}
	}
	methodsOf := func(t types.Type) {
		if types.IsInterface(t) {
			return
		}
		for sel := range c.prog.MethodSets.MethodSet(t).Methods() {
			if sel.Obj().(*types.Func).Signature().TypeParams() == nil {
				function(c.prog.MethodValue(sel))
			}
		}
	}
	own := c.prog.Package(c.pkg.types)
	if own == nil {
		return seen
	}
	for _, mem := range own.Members {
		switch mem := mem.(type) {
		case *ssa.Function:
			function(mem)
		case *ssa.Type:
			if !ast.IsExported(mem.Name()) || types.IsInterface(mem.Type()) {
				continue
			}
			if named, ok := mem.Type().(*types.Named); ok && named.TypeParams() == nil {
				methodsOf(named)
				methodsOf(types.NewPointer(named))
			}
		}
	}
	for _, t := range c.runtimeTypes() {
		methodsOf(t)
	}
	return seen
}

func (c *checker) runtimeTypes() []types.Type {
	roots, ok := makeInterfaceTypes(c.prog)
	if !ok || !check.Rejects(true) {
		roots = c.prog.RuntimeTypes()
	}
	m := mentions{pkg: c.pkg.types, memo: map[types.Type]bool{}}
	var out []types.Type
	var set typeutil.Map
	var visit func(t types.Type, access bool)
	visit = func(t types.Type, access bool) {
		t = types.Unalias(t)
		if !m.of(t) {
			return
		}
		if access {
			if set.At(t) != nil {
				return
			}
			set.Set(t, true)
			out = append(out, t)
		}
		for method := range c.prog.MethodSets.MethodSet(t).Methods() {
			sig := method.Type().(*types.Signature)
			if sig.TypeParams() != nil {
				continue
			}
			visit(sig.Params(), false)
			visit(sig.Results(), false)
		}
		switch t := t.(type) {
		case *types.Pointer:
			visit(t.Elem(), true)
		case *types.Slice:
			visit(t.Elem(), true)
		case *types.Chan:
			visit(t.Elem(), true)
		case *types.Map:
			visit(t.Key(), true)
			visit(t.Elem(), true)
		case *types.Signature:
			visit(t.Params(), false)
			visit(t.Results(), false)
		case *types.Named:
			visit(types.NewPointer(t), true)
			visit(t.Underlying(), false)
		case *types.Array:
			visit(t.Elem(), true)
		case *types.Struct:
			for i := range t.NumFields() {
				visit(t.Field(i).Type(), true)
			}
		case *types.Tuple:
			for i := range t.Len() {
				visit(t.At(i).Type(), true)
			}
		}
	}
	for _, t := range roots {
		visit(t, true)
	}
	return out
}

type mentions struct {
	pkg  *types.Package
	memo map[types.Type]bool
}

func (m mentions) of(t types.Type) bool {
	if t == nil {
		return false
	}
	if v, ok := m.memo[t]; ok {
		return v
	}
	m.memo[t] = false
	v := m.walk(t)
	m.memo[t] = v
	return v
}

func (m mentions) walk(t types.Type) bool {
	switch t := t.(type) {
	case *types.Alias:
		return m.of(types.Unalias(t))
	case *types.Named:
		if t.Obj().Pkg() == m.pkg {
			return true
		}
		for a := range t.TypeArgs().Types() {
			if m.of(a) {
				return true
			}
		}
	case *types.Pointer:
		return m.of(t.Elem())
	case *types.Slice:
		return m.of(t.Elem())
	case *types.Array:
		return m.of(t.Elem())
	case *types.Chan:
		return m.of(t.Elem())
	case *types.Map:
		return m.of(t.Key()) || m.of(t.Elem())
	case *types.Signature:
		return m.of(t.Params()) || m.of(t.Results())
	case *types.Tuple:
		for v := range t.Variables() {
			if m.of(v.Type()) {
				return true
			}
		}
	case *types.Struct:
		for f := range t.Fields() {
			if m.of(f.Type()) {
				return true
			}
		}
	case *types.Interface:
		for i := range t.NumEmbeddeds() {
			if m.of(t.EmbeddedType(i)) {
				return true
			}
		}
		for f := range t.ExplicitMethods() {
			if m.of(f.Type()) {
				return true
			}
		}
	}
	return false
}

func makeInterfaceTypes(prog *ssa.Program) ([]types.Type, bool) {
	v := reflect.ValueOf(prog).Elem()
	set, mu := v.FieldByName("makeInterfaceTypes"), v.FieldByName("makeInterfaceTypesMu")
	if !set.IsValid() || set.Kind() != reflect.Map || set.Type().Key() != reflect.TypeFor[types.Type]() ||
		!mu.IsValid() || mu.Type() != reflect.TypeFor[sync.Mutex]() {
		return nil, false
	}
	lock := (*sync.Mutex)(unsafe.Pointer(mu.UnsafeAddr()))
	lock.Lock()
	defer lock.Unlock()
	set = reflect.NewAt(set.Type(), unsafe.Pointer(set.UnsafeAddr())).Elem()
	out := make([]types.Type, 0, set.Len())
	for it := set.MapRange(); it.Next(); {
		out = append(out, it.Key().Interface().(types.Type))
	}
	return out, true
}
