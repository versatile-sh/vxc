package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

const maxDocLines = 2

func directive(text string) bool {
	return strings.HasPrefix(text, "//go:") || strings.HasPrefix(text, "// +build") || strings.HasPrefix(text, "//export ")
}

func docKey(d *ast.FuncDecl) string {
	if d.Recv == nil {
		return d.Name.Name
	}
	return receiver(d) + "." + d.Name.Name
}

func keptDoc(g *ast.CommentGroup) string {
	if g == nil {
		return ""
	}
	var lines []string
	for _, c := range g.List {
		if directive(c.Text) {
			continue
		}
		if !strings.HasPrefix(c.Text, "//") {
			return ""
		}
		lines = append(lines, c.Text)
	}
	if len(lines) == 0 || len(lines) > maxDocLines {
		return ""
	}
	return strings.Join(lines, "\n")
}

func strip(f *ast.File) map[string]string {
	docs := map[string]string{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			docs[docKey(d)] = keptDoc(d.Doc)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				var names []*ast.Ident
				var doc *ast.CommentGroup
				switch s := spec.(type) {
				case *ast.TypeSpec:
					names, doc = []*ast.Ident{s.Name}, s.Doc
				case *ast.ValueSpec:
					names, doc = s.Names, s.Doc
				}
				if doc == nil && !d.Lparen.IsValid() {
					doc = d.Doc
				}
				if len(names) > 0 {
					docs[names[0].Name] = keptDoc(doc)
				}
			}
		}
	}
	var kept []*ast.CommentGroup
	for _, g := range f.Comments {
		var list []*ast.Comment
		for _, c := range g.List {
			if directive(c.Text) {
				list = append(list, c)
			}
		}
		if len(list) > 0 {
			kept = append(kept, &ast.CommentGroup{List: list})
		}
	}
	if kept == nil {
		kept = []*ast.CommentGroup{}
	}
	f.Comments, f.Doc = kept, nil
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			x.Doc = nil
		case *ast.FuncDecl:
			x.Doc = nil
		case *ast.TypeSpec:
			x.Doc, x.Comment = nil, nil
		case *ast.ValueSpec:
			x.Doc, x.Comment = nil, nil
		case *ast.ImportSpec:
			x.Doc, x.Comment = nil, nil
		case *ast.Field:
			x.Doc, x.Comment = nil, nil
		}
		return true
	})
	return docs
}

func withoutInit(f *ast.File, taken map[string]bool) []string {
	var names []string
	var calls []ast.Decl
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != "init" || fn.Body == nil {
			continue
		}
		name := "setup"
		for i := 2; taken[name]; i++ {
			name = fmt.Sprintf("setup%d", i)
		}
		taken[name] = true
		fn.Name.Name = name
		fn.Type.Results = &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("bool")}}}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				x.Results = []ast.Expr{ast.NewIdent("true")}
			}
			return true
		})
		fn.Body.List = append(fn.Body.List, &ast.ReturnStmt{Results: []ast.Expr{ast.NewIdent("true")}})
		calls = append(calls, &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{
			Names:  []*ast.Ident{ast.NewIdent("_")},
			Values: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent(name)}},
		}}})
		names = append(names, name)
	}
	f.Decls = append(f.Decls, calls...)
	return names
}

type insertion struct {
	offset int
	text   string
}

func exported(name string) bool {
	return ast.IsExported(name)
}

func documented(src []byte, docs map[string]string, pkgDoc, linter string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var ins []insertion
	at := func(pos token.Pos, doc *ast.CommentGroup) int {
		if doc != nil {
			pos = doc.Pos()
		}
		p := fset.Position(pos)
		return p.Offset - p.Column + 1
	}
	text := func(key, name, indent string) string {
		doc := docs[key]
		switch {
		case doc != "":
		case name == "Analyzer":
			doc = "// Analyzer reports what the hosted " + linter + " reports."
		default:
			doc = "// " + name + " is kept from the upstream " + linter + "."
		}
		return indent + strings.ReplaceAll(doc, "\n", "\n"+indent) + "\n"
	}
	if pkgDoc != "" {
		ins = append(ins, insertion{at(f.Package, nil), pkgDoc + "\n"})
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if exported(d.Name.Name) && (d.Recv == nil || exported(receiver(d))) {
				ins = append(ins, insertion{at(d.Pos(), d.Doc), text(docKey(d), d.Name.Name, "")})
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				var names []*ast.Ident
				var doc *ast.CommentGroup
				switch s := spec.(type) {
				case *ast.TypeSpec:
					names, doc = []*ast.Ident{s.Name}, s.Doc
				case *ast.ValueSpec:
					names, doc = s.Names, s.Doc
				}
				public := false
				for _, n := range names {
					public = public || exported(n.Name)
				}
				if !public {
					continue
				}
				if d.Lparen.IsValid() {
					ins = append(ins, insertion{at(spec.Pos(), doc), text(names[0].Name, names[0].Name, "\t")})
				} else {
					ins = append(ins, insertion{at(d.Pos(), d.Doc), text(names[0].Name, names[0].Name, "")})
				}
			}
		}
	}
	sort.Slice(ins, func(i, j int) bool { return ins[i].offset > ins[j].offset })
	for _, in := range ins {
		src = append(src[:in.offset:in.offset], append([]byte(in.text), src[in.offset:]...)...)
	}
	return bytes.TrimLeft(src, "\n"), nil
}
