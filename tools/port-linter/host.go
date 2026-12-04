package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type hostFile struct {
	ast        *ast.File
	src        []byte
	imports    map[string]string
	unresolved map[*ast.Ident]bool
}

type topDecl struct {
	file *hostFile
	node ast.Node
	tok  token.Token
}

type hostPkg struct {
	fset    *token.FileSet
	files   []*hostFile
	top     map[string]*topDecl
	methods map[string][]*topDecl
}

type hostLinter struct {
	kind        string
	upstream    string
	expr        string
	fn          string
	settings    string
	decls       []string
	imports     map[string]string
	or          bool
	unsupported []string
}

type edit struct {
	from, to token.Pos
	text     string
}

var majorVersion = regexp.MustCompile(`^v\d+$`)

func importName(spec *ast.ImportSpec) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	p, _ := strconv.Unquote(spec.Path.Value)
	base := path.Base(p)
	if majorVersion.MatchString(base) {
		base = path.Base(path.Dir(p))
	}
	return strings.TrimPrefix(base, "go-")
}

func loadHost(dir string) (*hostPkg, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pkg := &hostPkg{fset: token.NewFileSet(), top: map[string]*topDecl{}, methods: map[string][]*topDecl{}}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		name := filepath.Join(dir, e.Name())
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(pkg.fset, name, src, 0)
		if err != nil {
			return nil, err
		}
		hf := &hostFile{ast: f, src: src, imports: map[string]string{}, unresolved: map[*ast.Ident]bool{}}
		for _, spec := range f.Imports {
			hf.imports[importName(spec)], _ = strconv.Unquote(spec.Path.Value)
		}
		for _, id := range f.Unresolved {
			hf.unresolved[id] = true
		}
		pkg.files = append(pkg.files, hf)
		pkg.index(hf)
	}
	return pkg, nil
}

func (pkg *hostPkg) index(hf *hostFile) {
	for _, d := range hf.ast.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				pkg.top[d.Name.Name] = &topDecl{file: hf, node: d, tok: token.FUNC}
				continue
			}
			recv := receiver(d)
			pkg.methods[recv] = append(pkg.methods[recv], &topDecl{file: hf, node: d, tok: token.FUNC})
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					pkg.top[s.Name.Name] = &topDecl{file: hf, node: s, tok: token.TYPE}
				case *ast.ValueSpec:
					for _, n := range s.Names {
						pkg.top[n.Name] = &topDecl{file: hf, node: s, tok: d.Tok}
					}
				}
			}
		}
	}
}

func receiver(d *ast.FuncDecl) string {
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.ParenExpr:
			t = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}

func (pkg *hostPkg) registration(name string) (*hostFile, *ast.CallExpr) {
	quoted := strconv.Quote(name)
	for _, hf := range pkg.files {
		var found *ast.CallExpr
		ast.Inspect(hf.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 {
				return true
			}
			fun, ok := call.Fun.(*ast.Ident)
			lit, isLit := call.Args[0].(*ast.BasicLit)
			if ok && isLit && lit.Value == quoted && slices.Contains([]string{"named", "configurable", "checked"}, fun.Name) {
				found = call
			}
			return found == nil
		})
		if found != nil {
			return hf, found
		}
	}
	return nil, nil
}

func (pkg *hostPkg) linter(name string) (hostLinter, error) {
	hf, call := pkg.registration(name)
	if call == nil {
		return hostLinter{}, fmt.Errorf("lint/host registers no %q through named, configurable or checked: port it by hand", name)
	}
	h := hostLinter{kind: call.Fun.(*ast.Ident).Name, imports: map[string]string{}}
	tr := &transplant{pkg: pkg, h: &h, seen: map[ast.Node]bool{}, paths: map[string]bool{}}
	if h.kind == "named" {
		edits := tr.walk(hf, call.Args[1])
		h.expr = rewritten(hf.src, pkg.fset, call.Args[1].Pos(), call.Args[1].End(), edits)
	} else {
		fn, ok := call.Args[1].(*ast.Ident)
		if !ok || pkg.top[fn.Name] == nil {
			return h, fmt.Errorf("lint/host builds %q with %s, not a function of package host: port it by hand", name, source(hf.src, pkg.fset, call.Args[1]))
		}
		decl := pkg.top[fn.Name].node.(*ast.FuncDecl)
		if decl.Type.Params.NumFields() != 1 {
			return h, fmt.Errorf("%s does not take one settings value", fn.Name)
		}
		h.fn = fn.Name
		h.settings = source(pkg.top[fn.Name].file.src, pkg.fset, decl.Type.Params.List[0].Type)
		tr.visit(fn.Name)
	}
	var ups []string
	for p := range tr.paths {
		ups = append(ups, p)
	}
	sort.Strings(ups)
	if len(ups) != 1 {
		return h, fmt.Errorf("lint/host builds %q from %d upstream packages %v: port it by hand", name, len(ups), ups)
	}
	h.upstream = ups[0]
	return h, nil
}

type transplant struct {
	pkg   *hostPkg
	h     *hostLinter
	seen  map[ast.Node]bool
	paths map[string]bool
}

func external(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	return strings.Contains(first, ".") && !strings.HasPrefix(p, "golang.org/x/tools/go/") && p != typedapi && p != shared
}

func (tr *transplant) visit(name string) {
	d := tr.pkg.top[name]
	if d == nil || tr.seen[d.node] {
		return
	}
	tr.seen[d.node] = true
	edits := tr.walk(d.file, d.node)
	text := rewritten(d.file.src, tr.pkg.fset, d.node.Pos(), d.node.End(), edits)
	if d.tok != token.FUNC {
		text = d.tok.String() + " " + text
	}
	tr.h.decls = append(tr.h.decls, text)
	if d.tok != token.TYPE {
		return
	}
	for _, m := range tr.pkg.methods[name] {
		tr.seen[m.node] = true
		tr.h.decls = append(tr.h.decls, rewritten(m.file.src, tr.pkg.fset, m.node.Pos(), m.node.End(), tr.walk(m.file, m.node)))
	}
}

func (tr *transplant) warning(hf *hostFile, n ast.Node) bool {
	stmt, ok := n.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return false
	}
	return tr.selects(hf, call.Fun, "fmt", "") && tr.selects(hf, call.Args[0], shared, "Warnings")
}

func (tr *transplant) selects(hf *hostFile, e ast.Expr, pkgPath, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && hf.unresolved[x] && hf.imports[x.Name] == pkgPath && (name == "" || sel.Sel.Name == name)
}

func (tr *transplant) walk(hf *hostFile, root ast.Node) []edit {
	var edits []edit
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if tr.warning(hf, n) {
			edits = append(edits, tr.line(hf, n))
			return false
		}
		switch x := n.(type) {
		case *ast.SelectorExpr:
			id, ok := x.X.(*ast.Ident)
			if !ok || !hf.unresolved[id] || hf.imports[id.Name] == "" || tr.pkg.top[id.Name] != nil {
				return true
			}
			p := hf.imports[id.Name]
			switch {
			case p == shared && x.Sel.Name == "Or":
				edits = append(edits, edit{from: x.Pos(), to: x.End(), text: "or"})
				tr.h.or = true
			case p == shared:
				tr.h.unsupported = append(tr.h.unsupported, fmt.Sprintf("the hosted settings use shared.%s of lint/host, which a native package cannot import: write its equivalent in vxc.go", x.Sel.Name))
				tr.h.imports[id.Name] = p
			case external(p):
				tr.paths[p] = true
				edits = append(edits, edit{from: x.X.Pos(), to: x.Sel.Pos()})
			default:
				tr.h.imports[id.Name] = p
			}
			return false
		case *ast.Ident:
			d := tr.pkg.top[x.Name]
			if d == nil {
				return true
			}
			if x.Obj != nil && x.Obj.Decl == d.node || x.Obj == nil && hf.unresolved[x] {
				tr.visit(x.Name)
			}
		}
		return true
	})
	return edits
}

func (tr *transplant) line(hf *hostFile, n ast.Node) edit {
	file := tr.pkg.fset.File(n.Pos())
	from, to := file.Offset(n.Pos()), file.Offset(n.End())
	for from > 0 && (hf.src[from-1] == ' ' || hf.src[from-1] == '\t') {
		from--
	}
	if to < len(hf.src) && hf.src[to] == '\n' {
		to++
	}
	return edit{from: file.Pos(from), to: file.Pos(to)}
}

func source(src []byte, fset *token.FileSet, n ast.Node) string {
	return string(src[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset])
}

func rewritten(src []byte, fset *token.FileSet, from, to token.Pos, edits []edit) string {
	sort.Slice(edits, func(i, j int) bool { return edits[i].from < edits[j].from })
	var b strings.Builder
	at := fset.Position(from).Offset
	for _, e := range edits {
		b.Write(src[at:fset.Position(e.from).Offset])
		b.WriteString(e.text)
		at = fset.Position(e.to).Offset
	}
	b.Write(src[at:fset.Position(to).Offset])
	return b.String()
}
