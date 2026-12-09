package typed

import (
	"context"
	"fmt"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/objectpath"
)

type factHead struct{ Analyzer, Obj, Type string }

type factSet struct {
	Heads  []factHead
	Stream []byte
}

type factKey struct {
	analyzer, path, obj string
	typ                 reflect.Type
}

type objFact struct {
	a   *analysis.Analyzer
	obj types.Object
	typ reflect.Type
}

type pkgFact struct {
	a   *analysis.Analyzer
	typ reflect.Type
}

type factStore struct {
	n         *node
	imports   map[string]*types.Package
	enc       *objectpath.Encoder
	scopeOnce sync.Once
	scope     map[string]*node
	mu        sync.Mutex
	objs      map[objFact]analysis.Fact
	order     []objFact
	pkgs      map[pkgFact]analysis.Fact
}

func newFactStore(n *node, imports map[string]*types.Package) *factStore {
	return &factStore{n: n, imports: imports, enc: new(objectpath.Encoder), objs: map[objFact]analysis.Fact{}, pkgs: map[pkgFact]analysis.Fact{}}
}

func (s *factStore) owner(path string) *node {
	s.scopeOnce.Do(func() {
		s.scope = map[string]*node{}
		var walk func(*node)
		walk = func(n *node) {
			for _, d := range n.deps {
				if _, ok := s.scope[d.pkg.Path()]; !ok {
					s.scope[d.pkg.Path()] = d
					walk(d)
				}
			}
		}
		walk(s.n)
	})
	return s.scope[path]
}

func (s *factStore) lookup(ctx context.Context, a *analysis.Analyzer, path, obj string, fact analysis.Fact) bool {
	o := s.owner(path)
	if o == nil {
		return false
	}
	var m map[factKey]analysis.Fact
	s.n.within(ctx, "factsdecode", func(context.Context) { m = o.facts() })
	f, ok := m[factKey{a.Name, path, obj, reflect.TypeOf(fact)}]
	if ok {
		reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
	}
	return ok
}

func (s *factStore) bind(ctx context.Context, pass *analysis.Pass, a *analysis.Analyzer) {
	pass.ImportObjectFact = func(obj types.Object, fact analysis.Fact) bool {
		if obj.Pkg() == pass.Pkg {
			s.mu.Lock()
			defer s.mu.Unlock()
			f, ok := s.objs[objFact{a, obj, reflect.TypeOf(fact)}]
			if ok {
				reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
			}
			return ok
		}
		if obj.Pkg() == nil {
			return false
		}
		if o, shared := s.n.g.byTypes.Load(obj.Pkg()); shared {
			f, ok := o.(*node).factIndex(a.Name)[factAt{obj, reflect.TypeOf(fact)}]
			if ok {
				reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
			}
			return ok
		}
		p, err := s.enc.For(obj)
		if err != nil {
			return false
		}
		return s.lookup(ctx, a, obj.Pkg().Path(), string(p), fact)
	}
	pass.ExportObjectFact = func(obj types.Object, fact analysis.Fact) {
		k := objFact{a, obj, reflect.TypeOf(fact)}
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.objs[k]; !ok {
			s.order = append(s.order, k)
		}
		s.objs[k] = fact
	}
	pass.ImportPackageFact = func(pkg *types.Package, fact analysis.Fact) bool {
		if pkg == pass.Pkg {
			s.mu.Lock()
			defer s.mu.Unlock()
			f, ok := s.pkgs[pkgFact{a, reflect.TypeOf(fact)}]
			if ok {
				reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
			}
			return ok
		}
		return s.lookup(ctx, a, pkg.Path(), "", fact)
	}
	pass.ExportPackageFact = func(fact analysis.Fact) {
		s.mu.Lock()
		s.pkgs[pkgFact{a, reflect.TypeOf(fact)}] = fact
		s.mu.Unlock()
	}
	pass.AllObjectFacts = func() []analysis.ObjectFact { return s.allObjects(a) }
	pass.AllPackageFacts = func() []analysis.PackageFact { return s.allPackages(a, pass.Pkg) }
}

func (s *factStore) pkg(path string, o *node) *types.Package {
	if p := s.imports[path]; p != nil {
		return p
	}
	if s.n.g.opts.Levers.SharedImports && o.types.Complete() {
		return o.types
	}
	return nil
}

func (s *factStore) allObjects(a *analysis.Analyzer) []analysis.ObjectFact {
	var out []analysis.ObjectFact
	s.mu.Lock()
	for _, k := range s.order {
		if k.a == a {
			out = append(out, analysis.ObjectFact{Object: k.obj, Fact: s.objs[k]})
		}
	}
	s.mu.Unlock()
	s.owner("")
	for path, o := range s.scope {
		pkg := s.pkg(path, o)
		if pkg == nil {
			continue
		}
		out = append(out, o.objectFacts(a.Name, pkg)...)
	}
	return out
}

type factAt struct {
	obj types.Object
	typ reflect.Type
}

func (n *node) factIndex(analyzer string) map[factAt]analysis.Fact {
	if v, ok := n.indexed.Load(analyzer); ok {
		return v.(map[factAt]analysis.Fact)
	}
	index := map[factAt]analysis.Fact{}
	n.eachObjectFact(analyzer, n.types, func(f analysis.ObjectFact) {
		index[factAt{f.Object, reflect.TypeOf(f.Fact)}] = f.Fact
	})
	v, _ := n.indexed.LoadOrStore(analyzer, index)
	return v.(map[factAt]analysis.Fact)
}

func (n *node) objectFacts(analyzer string, pkg *types.Package) []analysis.ObjectFact {
	shared := pkg == n.types
	if shared {
		if v, ok := n.resolved.Load(analyzer); ok {
			return v.([]analysis.ObjectFact)
		}
	}
	var out []analysis.ObjectFact
	n.eachObjectFact(analyzer, pkg, func(f analysis.ObjectFact) { out = append(out, f) })
	if shared {
		n.resolved.Store(analyzer, out)
	}
	return out
}

func (n *node) eachObjectFact(analyzer string, pkg *types.Package, yield func(analysis.ObjectFact)) {
	for k, f := range n.facts() {
		if k.analyzer != analyzer || k.obj == "" {
			continue
		}
		if obj, err := objectpath.Object(pkg, objectpath.Path(k.obj)); err == nil {
			yield(analysis.ObjectFact{Object: obj, Fact: f})
		}
	}
}

func (s *factStore) allPackages(a *analysis.Analyzer, self *types.Package) []analysis.PackageFact {
	var out []analysis.PackageFact
	s.mu.Lock()
	for k, f := range s.pkgs {
		if k.a == a {
			out = append(out, analysis.PackageFact{Package: self, Fact: f})
		}
	}
	s.mu.Unlock()
	s.owner("")
	for path, o := range s.scope {
		pkg := s.pkg(path, o)
		if pkg == nil {
			continue
		}
		for k, f := range o.facts() {
			if k.analyzer == a.Name && k.obj == "" {
				out = append(out, analysis.PackageFact{Package: pkg, Fact: f})
			}
		}
	}
	return out
}

type exported struct {
	head factHead
	fact analysis.Fact
}

func (s *factStore) encode() (factSet, error) {
	var out []exported
	add := func(a *analysis.Analyzer, obj string, fact analysis.Fact) {
		out = append(out, exported{factHead{Analyzer: a.Name, Obj: obj, Type: factTypeName(reflect.TypeOf(fact))}, fact})
	}
	for _, k := range s.order {
		if p, err := s.enc.For(k.obj); err == nil {
			add(k.a, string(p), s.objs[k])
		}
	}
	for k, f := range s.pkgs {
		add(k.a, "", f)
	}
	slices.SortStableFunc(out, func(a, b exported) int {
		return strings.Compare(a.head.Analyzer+"\x00"+a.head.Obj+"\x00"+a.head.Type, b.head.Analyzer+"\x00"+b.head.Obj+"\x00"+b.head.Type)
	})
	out = slices.CompactFunc(out, func(a, b exported) bool { return a.head == b.head })
	var set factSet
	enc := newFactEncoder()
	for _, e := range out {
		set.Heads = append(set.Heads, e.head)
		if hasFields(reflect.TypeOf(e.fact)) {
			if err := enc.encode(e.fact); err != nil {
				return factSet{}, err
			}
		}
	}
	set.Stream = enc.b
	return set, nil
}

func hasFields(t reflect.Type) bool {
	return t.Elem().Kind() != reflect.Struct || t.Elem().NumField() > 0
}

func factTypesOf(as []*analysis.Analyzer) map[string]reflect.Type {
	out := map[string]reflect.Type{}
	for _, x := range closure(as) {
		for _, f := range x.FactTypes {
			t := reflect.TypeOf(f)
			out[x.Name+"\x00"+factTypeName(t)] = t
		}
	}
	return out
}

func lookupFactType(types map[string]reflect.Type, analyzer, name string) (reflect.Type, bool) {
	if t, ok := types[analyzer+"\x00"+name]; ok {
		return t, true
	}
	base := name[strings.LastIndex(name, ".")+1:]
	var found reflect.Type
	for k, t := range types {
		a, n, _ := strings.Cut(k, "\x00")
		if a != analyzer || n[strings.LastIndex(n, ".")+1:] != base {
			continue
		}
		if found != nil {
			return nil, false
		}
		found = t
	}
	return found, found != nil
}

func factTypeName(t reflect.Type) string {
	if e := t.Elem(); e.Name() != "" {
		return "*" + e.PkgPath() + "." + e.Name()
	}
	return t.String()
}

func (n *node) facts() map[factKey]analysis.Fact {
	n.factsOnce.Do(func() {
		n.factsMap = map[factKey]analysis.Fact{}
		path := n.pkg.Path()
		set := n.factSet()
		dec, err := newFactDecoder(set.Stream)
		if err != nil {
			n.brokenFacts(fmt.Errorf("%s: facts: %w", n.pkg.ID, err))
			return
		}
		for _, h := range set.Heads {
			t, ok := lookupFactType(n.g.factTypes, h.Analyzer, h.Type)
			if !ok {
				n.brokenFacts(fmt.Errorf("%s: facts: unknown fact type %s of %s", n.pkg.ID, h.Type, h.Analyzer))
				return
			}
			f := reflect.New(t.Elem()).Interface().(analysis.Fact)
			if hasFields(t) {
				if err := dec.decode(f); err != nil {
					n.brokenFacts(fmt.Errorf("%s: facts: decode %s of %s: %w", n.pkg.ID, h.Type, h.Analyzer, err))
					return
				}
			}
			n.factsMap[factKey{h.Analyzer, path, h.Obj, t}] = f
		}
	})
	return n.factsMap
}

func (n *node) brokenFacts(err error) {
	n.g.noSave.Store(true)
	n.g.fail(n.pkg.ID, err)
}
