package typed

import (
	"bytes"
	"encoding/gob"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/objectpath"
)

type factRecord struct {
	Analyzer, Obj, Type string
	Data                []byte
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
	n       *node
	imports map[string]*types.Package
	enc     *objectpath.Encoder
	scope   map[string]*node
	objs    map[objFact]analysis.Fact
	order   []objFact
	pkgs    map[pkgFact]analysis.Fact
}

func newFactStore(n *node, imports map[string]*types.Package) *factStore {
	return &factStore{n: n, imports: imports, enc: new(objectpath.Encoder), objs: map[objFact]analysis.Fact{}, pkgs: map[pkgFact]analysis.Fact{}}
}

func (s *factStore) owner(path string) *node {
	if s.scope == nil {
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
	}
	return s.scope[path]
}

func (s *factStore) lookup(a *analysis.Analyzer, path, obj string, fact analysis.Fact) bool {
	o := s.owner(path)
	if o == nil {
		return false
	}
	f, ok := o.facts()[factKey{a.Name, path, obj, reflect.TypeOf(fact)}]
	if ok {
		reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
	}
	return ok
}

func (s *factStore) bind(pass *analysis.Pass, a *analysis.Analyzer) {
	pass.ImportObjectFact = func(obj types.Object, fact analysis.Fact) bool {
		if obj.Pkg() == pass.Pkg {
			f, ok := s.objs[objFact{a, obj, reflect.TypeOf(fact)}]
			if ok {
				reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
			}
			return ok
		}
		if obj.Pkg() == nil {
			return false
		}
		p, err := s.enc.For(obj)
		if err != nil {
			return false
		}
		return s.lookup(a, obj.Pkg().Path(), string(p), fact)
	}
	pass.ExportObjectFact = func(obj types.Object, fact analysis.Fact) {
		k := objFact{a, obj, reflect.TypeOf(fact)}
		if _, ok := s.objs[k]; !ok {
			s.order = append(s.order, k)
		}
		s.objs[k] = fact
	}
	pass.ImportPackageFact = func(pkg *types.Package, fact analysis.Fact) bool {
		if pkg == pass.Pkg {
			f, ok := s.pkgs[pkgFact{a, reflect.TypeOf(fact)}]
			if ok {
				reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(f).Elem())
			}
			return ok
		}
		return s.lookup(a, pkg.Path(), "", fact)
	}
	pass.ExportPackageFact = func(fact analysis.Fact) { s.pkgs[pkgFact{a, reflect.TypeOf(fact)}] = fact }
	pass.AllObjectFacts = func() []analysis.ObjectFact { return s.allObjects(a) }
	pass.AllPackageFacts = func() []analysis.PackageFact { return s.allPackages(a, pass.Pkg) }
}

func (s *factStore) allObjects(a *analysis.Analyzer) []analysis.ObjectFact {
	var out []analysis.ObjectFact
	for _, k := range s.order {
		if k.a == a {
			out = append(out, analysis.ObjectFact{Object: k.obj, Fact: s.objs[k]})
		}
	}
	s.owner("")
	for path, o := range s.scope {
		pkg := s.imports[path]
		if pkg == nil {
			continue
		}
		for k, f := range o.facts() {
			if k.analyzer != a.Name || k.obj == "" {
				continue
			}
			if obj, err := objectpath.Object(pkg, objectpath.Path(k.obj)); err == nil {
				out = append(out, analysis.ObjectFact{Object: obj, Fact: f})
			}
		}
	}
	return out
}

func (s *factStore) allPackages(a *analysis.Analyzer, self *types.Package) []analysis.PackageFact {
	var out []analysis.PackageFact
	for k, f := range s.pkgs {
		if k.a == a {
			out = append(out, analysis.PackageFact{Package: self, Fact: f})
		}
	}
	s.owner("")
	for path, o := range s.scope {
		pkg := s.imports[path]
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

func (s *factStore) encode() ([]factRecord, error) {
	var out []factRecord
	add := func(a *analysis.Analyzer, obj string, fact analysis.Fact) error {
		data, err := encodeFact(fact)
		if err != nil {
			return err
		}
		out = append(out, factRecord{Analyzer: a.Name, Obj: obj, Type: reflect.TypeOf(fact).String(), Data: data})
		return nil
	}
	for _, k := range s.order {
		p, err := s.enc.For(k.obj)
		if err != nil {
			continue
		}
		if err := add(k.a, string(p), s.objs[k]); err != nil {
			return nil, err
		}
	}
	for k, f := range s.pkgs {
		if err := add(k.a, "", f); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(out, func(a, b factRecord) int {
		return strings.Compare(a.Analyzer+"\x00"+a.Obj+"\x00"+a.Type, b.Analyzer+"\x00"+b.Obj+"\x00"+b.Type)
	})
	return slices.CompactFunc(out, func(a, b factRecord) bool {
		return a.Analyzer == b.Analyzer && a.Obj == b.Obj && a.Type == b.Type
	}), nil
}

func (s *factStore) ownDecoded() map[factKey]analysis.Fact {
	out := map[factKey]analysis.Fact{}
	path := s.n.pkg.Path()
	for _, k := range s.order {
		if p, err := s.enc.For(k.obj); err == nil {
			out[factKey{k.a.Name, path, string(p), k.typ}] = s.objs[k]
		}
	}
	for k, f := range s.pkgs {
		out[factKey{k.a.Name, path, "", k.typ}] = f
	}
	return out
}

func encodeFact(f analysis.Fact) ([]byte, error) {
	if reflect.TypeOf(f).Elem().NumField() == 0 {
		return nil, nil
	}
	var b bytes.Buffer
	err := gob.NewEncoder(&b).Encode(f)
	return b.Bytes(), err
}

var factTypes = func() map[string]reflect.Type {
	out := map[string]reflect.Type{}
	for _, a := range Registry {
		for _, x := range closure([]*analysis.Analyzer{a.Analyzer}) {
			for _, f := range x.FactTypes {
				t := reflect.TypeOf(f)
				out[x.Name+"\x00"+t.String()] = t
			}
		}
	}
	return out
}()

func (n *node) facts() map[factKey]analysis.Fact {
	n.factsOnce.Do(func() {
		n.factsMap = map[factKey]analysis.Fact{}
		path := n.pkg.Path()
		for _, r := range n.records {
			t, ok := factTypes[r.Analyzer+"\x00"+r.Type]
			if !ok {
				continue
			}
			f := reflect.New(t.Elem()).Interface().(analysis.Fact)
			if len(r.Data) > 0 && gob.NewDecoder(bytes.NewReader(r.Data)).Decode(f) != nil {
				continue
			}
			n.factsMap[factKey{r.Analyzer, path, r.Obj, t}] = f
		}
	})
	return n.factsMap
}
