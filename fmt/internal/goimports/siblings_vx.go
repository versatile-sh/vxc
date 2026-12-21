package goimports

import (
	"go/ast"
	"go/token"
	"strings"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func storeSibling(p *syntax.Parser, name string, src []byte) *sibling {
	f, err := p.Parse(src)
	if err != nil || f == nil || f.Aborted {
		return nil
	}
	s := &sibling{name: name, pkg: storeIdent(f, f.Root(1).Name()), globals: map[string]bool{}, refs: References{}}
	for _, d := range f.Root(1).Decls() {
		if f.Kind[d] != vx.KindGenDecl {
			continue
		}
		if tok := f.TokKind[f.Tok[d]].Token(); tok != token.VAR && tok != token.CONST {
			continue
		}
		for _, spec := range f.GenDecl(d).Specs() {
			s.globals[storeIdent(f, f.ValueSpec(spec).Names()[0])] = true
		}
	}
	for _, id := range f.Imports {
		is := f.ImportSpec(id)
		path, local := string(f.TokText(f.Tok[is.Path()])), storeImportName(f, is)
		if path == `"C"` || local == "_" || local == "." {
			continue
		}
		s.imports = append(s.imports, ImportInfo{Name: local, ImportPath: strings.Trim(path, `"`)})
	}
	f.Each(vx.KindSelectorExpr, func(id vx.NodeID) {
		sel := f.SelectorExpr(id)
		if f.Kind[sel.X()] != vx.KindIdent {
			return
		}
		member := f.Name(f.Ident(sel.Sel()).NameID())
		if !ast.IsExported(string(member)) {
			return
		}
		x := f.Name(f.Ident(sel.X()).NameID())
		r := s.refs[string(x)]
		if r == nil {
			r = map[string]bool{}
			s.refs[string(x)] = r
		}
		if !r[string(member)] {
			r[string(member)] = true
		}
	})
	return s
}

func storeIdent(f *vx.File, id vx.NodeID) string {
	return string(f.Name(f.Ident(id).NameID()))
}
