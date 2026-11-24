// Package scope finds the uses of named package-level functions of one imported package in a file, honouring import
// aliases, dot imports and local declarations that shadow the import.
package scope

import (
	"go/ast"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/parser/semantic"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Kinds is the node kinds the visitors of NewVisitor read.
var Kinds = shallow.Kinds(vx.KindSelectorExpr, vx.KindIdent)

// NewVisitor returns the per-worker state of a NodeRule that reports, with format and the name, each unresolved selector
// or dot-imported identifier naming one of names of importPath, in the files applies accepts.
func NewVisitor(importPath string, names map[string]bool, applies func(shallow.Tree) bool, format string) shallow.Visitor {
	return &visitor{importPath: importPath, names: names, applies: applies, format: format, qualifiers: map[string]bool{}}
}

type visitor struct {
	importPath string
	names      map[string]bool
	applies    func(shallow.Tree) bool
	format     string

	qualifiers map[string]bool
	dot        bool
	t          shallow.Tree
	info       *semantic.Info
	report     port.Report
}

func (v *visitor) Plan(t shallow.Tree, report port.Report) (visit, ok bool) {
	if !v.applies(t) || !v.possible(t) {
		return false, true
	}
	if !t.Full {
		return false, false
	}
	v.t, v.info, v.report = t, t.Resolved(), report
	return true, true
}

func (v *visitor) possible(t shallow.Tree) bool {
	clear(v.qualifiers)
	v.dot = imports(v.qualifiers, t.Imports(), v.importPath)
	if len(v.qualifiers) == 0 && !v.dot {
		return false
	}
	var bare func([]byte) bool
	if v.dot {
		bare = v.named
	}
	return t.Selects(v.qualified, v.selected, bare)
}

func (v *visitor) Wants(t shallow.Tree, open, close uint32) bool {
	var bare func([]byte) bool
	if v.dot {
		bare = v.named
	}
	return t.SelectsIn(open+1, close, v.qualified, v.selected, bare)
}

func (v *visitor) named(name []byte) bool       { return v.names[string(name)] }
func (v *visitor) qualified(q []byte) bool      { return v.qualifiers[string(q)] }
func (v *visitor) selected(_, name []byte) bool { return v.names[string(name)] }

func (v *visitor) Visit(id vx.NodeID) {
	s, info := v.t.Store, v.info
	switch k := s.Kind[id]; {
	case k == vx.KindSelectorExpr:
		sel := s.SelectorExpr(id)
		if x := sel.X(); s.Kind[x] == vx.KindIdent && info.IsUnresolved(x) {
			if q, _ := v.t.Ident(x); v.qualifiers[string(q)] {
				if name, pos := v.t.Ident(sel.Sel()); v.names[string(name)] {
					v.report(pos, v.format, name)
				}
			}
		}
	case k == vx.KindIdent && v.dot && info.IsUnresolved(id) && !declaring(s, id):
		if name, pos := v.t.Ident(id); v.names[string(name)] {
			v.report(pos, v.format, name)
		}
	}
}

func declaring(s *vx.File, id vx.NodeID) bool {
	switch p := s.Parent(id); s.Kind[p] {
	case vx.KindSelectorExpr:
		return s.SelectorExpr(p).Sel() == id
	case vx.KindKeyValueExpr:
		return s.KeyValueExpr(p).Key() == id
	case vx.KindFuncDecl:
		return s.FuncDecl(p).Name() == id
	}
	return false
}

// Wants returns the uses of names that the imports of importPath allow in f, one per qualifier plus one bare for a dot import.
func Wants(f *ast.File, importPath string, names map[string]bool) []port.Use {
	qualifiers := map[string]bool{}
	dot := imports(qualifiers, shallow.ASTImports(f), importPath)
	match := func(name []byte) bool { return names[string(name)] }
	var out []port.Use
	for q := range qualifiers {
		out = append(out, port.Use{Qualifier: q, Match: match})
	}
	if dot {
		out = append(out, port.Use{Match: match})
	}
	return out
}

func imports(qualifiers map[string]bool, imps []shallow.Import, importPath string) (dot bool) {
	for _, spec := range imps {
		if !spec.OK || spec.Path != importPath {
			continue
		}
		switch {
		case spec.Name == nil:
			qualifiers[defaultName(importPath)] = true
		case string(spec.Name) == ".":
			dot = true
		case string(spec.Name) != "_":
			qualifiers[string(spec.Name)] = true
		}
	}
	return dot
}

func defaultName(importPath string) string {
	for i := len(importPath) - 1; i >= 0; i-- {
		if importPath[i] == '/' {
			return importPath[i+1:]
		}
	}
	return importPath
}
