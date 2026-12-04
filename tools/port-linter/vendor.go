package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type vfile struct {
	name       string
	ast        *ast.File
	test       bool
	docs       map[string]string
	unresolved map[*ast.Ident]bool
}

type vpackage struct {
	fset  *token.FileSet
	files []*vfile
}

const docWidth = 115

var helperCopies = [][2]string{
	{"golang.org/x/tools/internal/", "internal/xtools/"},
	{"github.com/gostaticanalysis/comment/passes/commentmap", "internal/analysisutil/comment/commentmap"},
	{"github.com/gostaticanalysis/comment", "internal/analysisutil/comment"},
	{"github.com/gostaticanalysis/analysisutil", "internal/analysisutil"},
}

func (u upstream) declares(name string) bool {
	return u.names[name]
}

func (u upstream) modulePath() string {
	rel, err := filepath.Rel(u.moduleDir, u.dir)
	if err != nil || rel == "." {
		return u.importPath
	}
	return strings.TrimSuffix(u.importPath, "/"+filepath.ToSlash(rel))
}

func (p *port) vendor() error {
	p.upstream.pkg = strings.NewReplacer("-", "_", ".", "_").Replace(p.name)
	p.upstream.names = map[string]bool{}
	queue := []string{p.upstream.importPath}
	done := map[string]bool{}
	for len(queue) > 0 {
		imp := queue[0]
		queue = queue[1:]
		if done[imp] {
			continue
		}
		done[imp] = true
		more, err := p.vendorPackage(imp)
		if err != nil {
			return err
		}
		queue = append(queue, more...)
	}
	if err := p.license(); err != nil {
		return err
	}
	data := filepath.Join(p.upstream.dir, "testdata")
	if _, err := os.Stat(data); err == nil {
		if err := copyTree(data, filepath.Join(p.target, "testdata")); err != nil {
			return err
		}
	}
	return nil
}

func (p *port) license() error {
	for _, name := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "LICENCE", "COPYING"} {
		raw, err := os.ReadFile(filepath.Join(p.upstream.moduleDir, name))
		if err == nil {
			p.upstream.license = string(raw)
			return os.WriteFile(filepath.Join(p.target, "LICENSE"), raw, 0o644)
		}
	}
	p.left("the upstream module has no LICENSE file: add lint/typed/native/%s/LICENSE", p.name)
	return nil
}

func (p *port) placed(imp string) (dir, target, vxc string) {
	u := p.upstream
	if imp == u.importPath {
		return u.dir, p.target, vxcNative + p.name
	}
	rel := strings.TrimPrefix(imp, u.modulePath()+"/")
	sub := path.Join("internal", inner(rel))
	return filepath.Join(u.moduleDir, filepath.FromSlash(rel)), filepath.Join(p.target, filepath.FromSlash(sub)), vxcNative + p.name + "/" + sub
}

func inner(rel string) string {
	var kept []string
	for _, e := range strings.Split(rel, "/") {
		if e != "internal" {
			kept = append(kept, e)
		}
	}
	if len(kept) == 0 {
		return "core"
	}
	return path.Join(kept...)
}

func (p *port) moved(imp string) (string, bool) {
	u := p.upstream
	if imp == u.importPath || strings.HasPrefix(imp, u.modulePath()+"/") {
		_, _, vxc := p.placed(imp)
		return vxc, true
	}
	for _, c := range helperCopies {
		var rel string
		switch {
		case strings.HasSuffix(c[0], "/") && strings.HasPrefix(imp, c[0]):
			rel = c[1] + strings.TrimPrefix(imp, c[0])
		case imp == c[0] || !strings.HasSuffix(c[0], "/") && strings.HasPrefix(imp, c[0]+"/"):
			rel = c[1] + strings.TrimPrefix(imp, c[0])
		default:
			continue
		}
		if _, err := os.Stat(p.native(filepath.FromSlash(rel))); err != nil {
			p.left("%s has no copy at lint/typed/native/%s: vendor it or keep the import", imp, rel)
			return imp, false
		}
		return vxcNative + rel, false
	}
	if first, _, _ := strings.Cut(imp, "/"); strings.Contains(first, ".") && !strings.HasPrefix(imp, "golang.org/x/tools/") {
		p.note("keeps the third-party import %s", imp)
	}
	return imp, false
}

func (p *port) vendorPackage(imp string) ([]string, error) {
	dir, target, _ := p.placed(imp)
	main := imp == p.upstream.importPath
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	pkg := &vpackage{fset: token.NewFileSet()}
	embedded := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || !main && strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(pkg.fset, filepath.Join(dir, e.Name()), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		vf := &vfile{name: e.Name(), ast: f, test: strings.HasSuffix(e.Name(), "_test.go"), unresolved: map[*ast.Ident]bool{}}
		for _, id := range f.Unresolved {
			vf.unresolved[id] = true
		}
		for _, name := range embeds(f) {
			embedded[name] = true
		}
		pkg.files = append(pkg.files, vf)
	}
	for name := range embedded {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			p.left("%s embeds %s, which is not a plain file of the package: copy it by hand", imp, name)
			continue
		}
		if err := os.WriteFile(filepath.Join(target, name), raw, 0o644); err != nil {
			return nil, err
		}
		if strings.HasSuffix(name, ".go") {
			p.left("%s is embedded documentation copied as is: its comments break the doc-comment rule, so exclude it in vxc.yml or drop the embed", name)
		}
	}
	if main {
		p.upstream.others = otherAnalyzers(pkg)
	}
	old := ""
	var queue []string
	for _, vf := range pkg.files {
		if !vf.test {
			old = vf.ast.Name.Name
		}
	}
	for _, vf := range pkg.files {
		if embedded[vf.name] {
			continue
		}
		if main {
			if strings.HasSuffix(vf.ast.Name.Name, "_test") {
				vf.ast.Name.Name = p.upstream.pkg + "_test"
			} else {
				vf.ast.Name.Name = p.upstream.pkg
			}
		}
		for _, spec := range vf.ast.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			to, own := p.moved(imported)
			if own && imported != p.upstream.importPath {
				queue = append(queue, imported)
			}
			if to == imported {
				continue
			}
			if imported == p.upstream.importPath && spec.Name == nil && old != p.upstream.pkg {
				spec.Name = ast.NewIdent(old)
			}
			spec.Path.Value = strconv.Quote(to)
		}
		vf.docs = strip(vf.ast)
		if !vf.test {
			if main {
				for name := range topNames(vf.ast) {
					p.upstream.names[name] = true
				}
			}
			for _, name := range withoutInit(vf.ast, p.upstream.names) {
				p.note("%s: func init became %s, called from a package variable", vf.name, name)
			}
		}
	}
	for _, name := range lazily(pkg) {
		p.note("%s: package variable %s became a sync.OnceValue", imp, name)
	}
	first := true
	for _, vf := range pkg.files {
		if embedded[vf.name] {
			continue
		}
		ast.SortImports(pkg.fset, vf.ast)
		var buf bytes.Buffer
		if err := format.Node(&buf, pkg.fset, vf.ast); err != nil {
			return nil, fmt.Errorf("%s: %w", vf.name, err)
		}
		src := buf.Bytes()
		if !vf.test {
			doc := ""
			if first {
				doc = p.packageDoc(imp, main)
				first = false
			}
			if src, err = documented(src, vf.docs, doc, p.name); err != nil {
				return nil, fmt.Errorf("%s: %w", vf.name, err)
			}
		}
		if err := os.WriteFile(filepath.Join(target, vf.name), src, 0o644); err != nil {
			return nil, err
		}
	}
	return queue, nil
}

func (p *port) packageDoc(imp string, main bool) string {
	text := fmt.Sprintf("Package %s is %s of %s, owned by vxc.", path.Base(imp), strings.TrimPrefix(imp, p.upstream.modulePath()+"/"), p.name)
	if main {
		text = fmt.Sprintf("Package %s is the %s linter of %s %s, owned by vxc: comments stripped, imports on vxc's copies.", p.upstream.pkg, p.name, p.entry.Module, p.entry.Version)
	}
	lines := strings.Split(strings.TrimSuffix(wrapped(text, docWidth), "\n"), "\n")
	return "// " + strings.Join(lines, "\n// ")
}

func otherAnalyzers(pkg *vpackage) []string {
	var out []string
	for _, vf := range pkg.files {
		if !vf.test {
			continue
		}
		ast.Inspect(vf.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 4 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !strings.HasPrefix(sel.Sel.Name, "Run") {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); !ok || x.Name != "analysistest" {
				return true
			}
			id, ok := call.Args[2].(*ast.Ident)
			if !ok || id.Obj == nil || id.Obj.Kind != ast.Var {
				return true
			}
			if _, param := id.Obj.Decl.(*ast.Field); param {
				return true
			}
			for _, arg := range call.Args[3:] {
				if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					name, _ := strconv.Unquote(lit.Value)
					out = append(out, name)
				}
			}
			return true
		})
	}
	return out
}

func embeds(f *ast.File) []string {
	var names []string
	for _, g := range f.Comments {
		for _, c := range g.List {
			if rest, ok := strings.CutPrefix(c.Text, "//go:embed "); ok {
				names = append(names, strings.Fields(rest)...)
			}
		}
	}
	return names
}

func topNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				names[d.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					names[s.Name.Name] = true
				case *ast.ValueSpec:
					for _, n := range s.Names {
						names[n.Name] = true
					}
				}
			}
		}
	}
	return names
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(name string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, name)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), raw, 0o644)
	})
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
