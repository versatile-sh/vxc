package typed

import (
	"go/types"
	"slices"
)

type visibility struct {
	pkg   *types.Package
	names map[string]bool
	seen  map[types.Type]bool
	work  []types.Object
}

func visibleNames(pkg *types.Package) []string {
	v := &visibility{pkg: pkg, names: map[string]bool{}, seen: map[types.Type]bool{}}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		if obj := scope.Lookup(name); obj.Exported() {
			v.add(obj)
		}
	}
	for len(v.work) > 0 {
		obj := v.work[len(v.work)-1]
		v.work = v.work[:len(v.work)-1]
		v.object(obj)
	}
	out := make([]string, 0, len(v.names))
	for name := range v.names {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func (v *visibility) add(obj types.Object) {
	if obj.Pkg() != v.pkg || v.pkg.Scope().Lookup(obj.Name()) != obj || v.names[obj.Name()] {
		return
	}
	v.names[obj.Name()] = true
	v.work = append(v.work, obj)
}

func (v *visibility) object(obj types.Object) {
	v.visit(obj.Type())
	if tn, ok := obj.(*types.TypeName); ok {
		v.visit(tn.Type().Underlying())
	}
}

func (v *visibility) visit(t types.Type) {
	if t == nil || v.seen[t] {
		return
	}
	v.seen[t] = true
	switch t := t.(type) {
	case *types.Named:
		v.add(t.Obj())
		v.typeArgs(t.TypeArgs())
		if t.Obj().Pkg() != v.pkg {
			return
		}
		v.typeParams(t.TypeParams())
		v.visit(t.Underlying())
		for m := range t.Methods() {
			v.visit(m.Type())
		}
		if o := t.Origin(); o != t {
			v.visit(o)
		}
	case *types.Alias:
		v.add(t.Obj())
		v.typeArgs(t.TypeArgs())
		v.typeParams(t.TypeParams())
		v.visit(t.Rhs())
		if o := t.Origin(); o != t {
			v.visit(o)
		}
	case *types.TypeParam:
		v.visit(t.Constraint())
	case *types.Pointer:
		v.visit(t.Elem())
	case *types.Slice:
		v.visit(t.Elem())
	case *types.Array:
		v.visit(t.Elem())
	case *types.Chan:
		v.visit(t.Elem())
	case *types.Map:
		v.visit(t.Key())
		v.visit(t.Elem())
	case *types.Tuple:
		for x := range t.Variables() {
			v.visit(x.Type())
		}
	case *types.Struct:
		for f := range t.Fields() {
			v.visit(f.Type())
		}
	case *types.Signature:
		if r := t.Recv(); r != nil {
			v.visit(r.Type())
		}
		v.typeParams(t.TypeParams())
		v.typeParams(t.RecvTypeParams())
		v.visit(t.Params())
		v.visit(t.Results())
	case *types.Interface:
		for m := range t.ExplicitMethods() {
			v.visit(m.Type())
		}
		for e := range t.EmbeddedTypes() {
			v.visit(e)
		}
	case *types.Union:
		for x := range t.Terms() {
			v.visit(x.Type())
		}
	}
}

func (v *visibility) typeArgs(l *types.TypeList) {
	for t := range l.Types() {
		v.visit(t)
	}
}

func (v *visibility) typeParams(l *types.TypeParamList) {
	for t := range l.TypeParams() {
		v.visit(t)
	}
}
