// Package scope finds the uses of named package-level functions of one imported package in a file, honouring import
// aliases, dot imports and local declarations that shadow the import.
package scope

import (
	"go/ast"
	"go/token"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Kinds is the node kinds Visitor reads.
var Kinds = shallow.Kinds(vx.KindSelectorExpr, vx.KindIdent)

// Visitor returns the function that calls report for a selector or dot-imported identifier of the Full tree t naming one
// of names of importPath that resolves to no declaration of the file: a local declaration shadows the import in its own
// scope. It is nil when the file imports the package under no name the rule reads.
func Visitor(t shallow.Tree, importPath string, names map[string]bool, report func(pos token.Pos, name string)) func(vx.NodeID) {
	qualifiers, dot := imports(t.Imports(), importPath)
	if len(qualifiers) == 0 && !dot {
		return nil
	}
	s, info := t.Store, t.Resolved()
	return func(id vx.NodeID) {
		switch k := s.Kind[id]; {
		case k == vx.KindSelectorExpr:
			sel := s.SelectorExpr(id)
			if x := sel.X(); s.Kind[x] == vx.KindIdent && info.IsUnresolved(x) {
				if q, _ := t.Ident(x); qualifiers[string(q)] {
					if name, pos := t.Ident(sel.Sel()); names[string(name)] {
						report(pos, string(name))
					}
				}
			}
		case k == vx.KindIdent && dot && info.IsUnresolved(id) && !declaring(s, id):
			if name, pos := t.Ident(id); names[string(name)] {
				report(pos, string(name))
			}
		}
	}
}

func declaring(s *vx.File, id vx.NodeID) bool {
	switch p := s.Parent[id]; s.Kind[p] {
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
	qualifiers, dot := imports(shallow.ASTImports(f), importPath)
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

func imports(imps []shallow.Import, importPath string) (map[string]bool, bool) {
	qualifiers := map[string]bool{}
	dot := false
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
	return qualifiers, dot
}

// Possible reports whether the tokens of t may hold a use Uses would report; when false, Uses reports nothing.
func Possible(t shallow.Tree, importPath string, names map[string]bool) bool {
	qualifiers, dot := imports(t.Imports(), importPath)
	if len(qualifiers) == 0 && !dot {
		return false
	}
	named := func(name []byte) bool { return names[string(name)] }
	var bare func([]byte) bool
	if dot {
		bare = named
	}
	return t.Selects(func(q []byte) bool { return qualifiers[string(q)] }, func(_, name []byte) bool { return named(name) }, bare)
}

func defaultName(importPath string) string {
	for i := len(importPath) - 1; i >= 0; i-- {
		if importPath[i] == '/' {
			return importPath[i+1:]
		}
	}
	return importPath
}
