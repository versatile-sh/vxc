package main

import (
	"go/ast"
	"go/token"
	"strconv"
)

const minLazyElements = 16

type lazy struct {
	file  *vfile
	spec  *ast.ValueSpec
	typ   ast.Expr
	uses  []*ast.Ident
	risky bool
}

func lazyType(vf *vfile, v ast.Expr) ast.Expr {
	switch x := v.(type) {
	case *ast.CallExpr:
		sel, ok := x.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "MustCompile" {
			return nil
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "regexp" && vf.unresolved[id] {
			return &ast.StarExpr{X: &ast.SelectorExpr{X: ast.NewIdent("regexp"), Sel: ast.NewIdent("Regexp")}}
		}
	case *ast.CompositeLit:
		if len(x.Elts) < minLazyElements {
			return nil
		}
		switch t := x.Type.(type) {
		case *ast.MapType:
			return t
		case *ast.ArrayType:
			if t.Len == nil {
				return t
			}
		}
	}
	return nil
}

func candidates(pkg *vpackage) map[string]*lazy {
	out := map[string]*lazy{}
	for _, vf := range pkg.files {
		if vf.test {
			continue
		}
		for _, d := range vf.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, spec := range g.Specs {
				s := spec.(*ast.ValueSpec)
				if len(s.Names) != 1 || len(s.Values) != 1 || s.Type != nil || ast.IsExported(s.Names[0].Name) || s.Names[0].Name == "_" {
					continue
				}
				if typ := lazyType(vf, s.Values[0]); typ != nil {
					out[s.Names[0].Name] = &lazy{file: vf, spec: s, typ: typ}
				}
			}
		}
	}
	return out
}

func written(id *ast.Ident, parent ast.Node) bool {
	switch p := parent.(type) {
	case *ast.AssignStmt:
		for _, l := range p.Lhs {
			if l == id {
				return true
			}
		}
	case *ast.UnaryExpr:
		return p.Op == token.AND
	case *ast.IncDecStmt:
		return true
	case *ast.KeyValueExpr:
		return p.Key == id
	case *ast.RangeStmt:
		return p.Key == id || p.Value == id
	case *ast.SelectorExpr:
		return p.Sel == id
	}
	return false
}

func lazily(pkg *vpackage) []string {
	found := candidates(pkg)
	if len(found) == 0 {
		return nil
	}
	for _, vf := range pkg.files {
		var stack []ast.Node
		depth := 0
		ast.Inspect(vf.ast, func(n ast.Node) bool {
			if n == nil {
				switch stack[len(stack)-1].(type) {
				case *ast.FuncDecl, *ast.FuncLit:
					depth--
				}
				stack = stack[:len(stack)-1]
				return false
			}
			switch n.(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				depth++
			}
			if id, ok := n.(*ast.Ident); ok {
				c := found[id.Name]
				parent := stack[len(stack)-1]
				switch {
				case c == nil || c.spec.Names[0] == id:
				case id.Obj != nil && id.Obj.Decl != c.spec || id.Obj == nil && !vf.unresolved[id]:
				case depth == 0 || written(id, parent) || vf.ast.Name.Name != c.file.ast.Name.Name:
					c.risky = true
				default:
					c.uses = append(c.uses, id)
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	var names []string
	for _, name := range sortedLazy(found) {
		c := found[name]
		if c.risky || len(c.uses) == 0 {
			continue
		}
		for _, id := range c.uses {
			id.Name += "()"
		}
		c.spec.Values[0] = &ast.CallExpr{
			Fun: &ast.SelectorExpr{X: ast.NewIdent("sync"), Sel: ast.NewIdent("OnceValue")},
			Args: []ast.Expr{&ast.FuncLit{
				Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: c.typ}}}},
				Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{c.spec.Values[0]}}}},
			}},
		}
		addImport(c.file.ast, "sync")
		names = append(names, name)
	}
	return names
}

func sortedLazy(m map[string]*lazy) []string {
	keys := map[string]bool{}
	for k := range m {
		keys[k] = true
	}
	return sortedKeys(keys)
}

func addImport(f *ast.File, path string) {
	quoted := strconv.Quote(path)
	for _, spec := range f.Imports {
		if spec.Path.Value == quoted {
			return
		}
	}
	spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: quoted}}
	f.Imports = append(f.Imports, spec)
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			g.Specs = append(g.Specs, spec)
			return
		}
	}
	f.Decls = append([]ast.Decl{&ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{spec}}}, f.Decls...)
}
