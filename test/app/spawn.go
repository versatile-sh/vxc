package app

import (
	"bytes"
	"debug/elf"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

var creators = map[string]map[string]bool{
	"os/exec": {"Command": true, "CommandContext": true, "Cmd": true},
	"plugin":  {"Open": true},
}

var fuzzOnly = map[string]bool{"internal/fuzz": true, "os/exec": true, "plugin": true}

type anchors map[string]bool

func reachable(roots []*load.Package) []*load.Package {
	seen := map[*load.Package]bool{}
	var out []*load.Package
	var walk func(p *load.Package)
	walk = func(p *load.Package) {
		if seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
		for _, i := range p.Imported {
			walk(i)
		}
	}
	for _, r := range roots {
		walk(r)
	}
	return out
}

func newAnchors(pkgs []*load.Package) anchors {
	out := anchors{}
	seen := map[string]bool{}
	for _, p := range pkgs {
		ip, _, _ := strings.Cut(p.ImportPath, " ")
		if p.Dir == "" || fuzzOnly[ip] || !slices.ContainsFunc(p.Imports, func(i string) bool { return creators[i] != nil }) {
			continue
		}
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles) {
			if path := filepath.Join(p.Dir, f); !seen[ip+" "+path] {
				seen[ip+" "+path] = true
				out.file(prefix(ip), path)
			}
		}
	}
	return out
}

func (a anchors) file(pkg, path string) {
	src, err := os.ReadFile(path)
	if err != nil {
		a[pkg+".init"], a[pkg+".glob."] = true, true
		return
	}
	head, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ImportsOnly)
	if err != nil {
		a[pkg+".init"], a[pkg+".glob."] = true, true
		return
	}
	if !slices.ContainsFunc(head.Imports, func(im *ast.ImportSpec) bool { return creators[strings.Trim(im.Path.Value, `"`)] != nil }) {
		return
	}
	af, err := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution)
	if err != nil {
		a[pkg+".init"], a[pkg+".glob."] = true, true
		return
	}
	locals, dot := map[string]map[string]bool{}, false
	for _, im := range af.Imports {
		ip := strings.Trim(im.Path.Value, `"`)
		if creators[ip] == nil {
			continue
		}
		name := ip[strings.LastIndex(ip, "/")+1:]
		if im.Name != nil {
			name = im.Name.Name
		}
		dot = dot || name == "."
		locals[name] = creators[ip]
	}
	if len(locals) == 0 {
		return
	}
	for _, d := range af.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			switch {
			case d.Tok == token.VAR && makes(d, locals, dot):
				a[pkg+".init"], a[pkg+".glob."] = true, true
			case d.Tok == token.TYPE && holdsByValue(d, locals, dot):
				a[pkg] = true
			}
		case *ast.FuncDecl:
			if !makes(d, locals, dot) {
				continue
			}
			if recv := receiver(d); recv != "" {
				a[pkg+".(*"+recv+")."+d.Name.Name], a[pkg+"."+recv+"."+d.Name.Name] = true, true
			} else {
				a[pkg+"."+d.Name.Name] = true
			}
		}
	}
}

func receiver(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) != 1 {
		return ""
	}
	t := d.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	switch x := t.(type) {
	case *ast.IndexExpr:
		t = x.X
	case *ast.IndexListExpr:
		t = x.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}

func holdsByValue(d *ast.GenDecl, locals map[string]map[string]bool, dot bool) bool {
	found := dot
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		switch x := n.(type) {
		case nil, *ast.StarExpr, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.InterfaceType:
		case *ast.ArrayType:
			if x.Len != nil {
				walk(x.Elt)
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && locals[id.Name]["Cmd"] && x.Sel.Name == "Cmd" {
				found = true
			}
		default:
			ast.Inspect(n, func(c ast.Node) bool {
				if c == n {
					return true
				}
				walk(c)
				return false
			})
		}
	}
	walk(d)
	return found
}

func makes(n ast.Node, locals map[string]map[string]bool, dot bool) bool {
	found := dot
	ast.Inspect(n, func(x ast.Node) bool {
		if se, ok := x.(*ast.SelectorExpr); ok && !found {
			if id, ok := se.X.(*ast.Ident); ok {
				found = locals[id.Name][se.Sel.Name]
			}
		}
		return !found
	})
	return found
}

func prefix(importPath string) string {
	slash := strings.LastIndex(importPath, "/")
	var b strings.Builder
	for i := 0; i < len(importPath); i++ {
		if c := importPath[i]; c <= ' ' || c == '.' && i > slash || c == '%' || c == '"' || c >= 0x7f {
			fmt.Fprintf(&b, "%%%02x", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func (a anchors) inert(bin string) bool {
	data := funcNames(bin)
	if data == nil {
		return false
	}
	for name := range bytes.SplitSeq(data, []byte{0}) {
		if a.named(string(name)) {
			return false
		}
	}
	return true
}

func (a anchors) named(name string) bool {
	if strings.Contains(name, "[") {
		name = dropTypeArgs(name)
	}
	for {
		if i := strings.LastIndexByte(name, '-'); i > strings.LastIndexByte(name, '.') {
			name = name[:i]
		}
		if a[name] {
			return true
		}
		i := strings.LastIndexByte(name, '.')
		if i < 0 || i < strings.LastIndexByte(name, '/') {
			return false
		}
		name = name[:i]
	}
}

func dropTypeArgs(s string) string {
	var b strings.Builder
	depth := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '[':
			depth++
		case c == ']' && depth > 0:
			depth--
		case depth == 0:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func funcNames(bin string) []byte {
	if f, err := elf.Open(bin); err == nil {
		defer f.Close()
		if s := f.Section(".gopclntab"); s != nil && s.Type != elf.SHT_NOBITS {
			if b, err := s.Data(); err == nil {
				return b
			}
		}
	}
	b, err := os.ReadFile(bin)
	if err != nil {
		return nil
	}
	return b
}
