// Package deprecated finds the declarations a doc comment marks "Deprecated: " and answers, about one object or one
// package at a time, whether it is one of them; it reads syntax, and types only to name the objects.
package deprecated

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/objectpath"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

const marker = "Deprecated: "

// Entry is one declared name with the notice of its doc comment.
type Entry struct {
	Name    *ast.Ident
	Message string
}

func notice(docs []*ast.CommentGroup) string {
	for _, doc := range docs {
		if doc == nil || check.Rejects(!mentions(doc)) {
			continue
		}
		for part := range strings.SplitSeq(doc.Text(), "\n\n") {
			if rest, ok := strings.CutPrefix(part, marker); ok {
				return strings.ReplaceAll(rest, "\n", " ")
			}
		}
	}
	return ""
}

func mentions(doc *ast.CommentGroup) bool {
	for _, c := range doc.List {
		if strings.Contains(c.Text, marker) {
			return true
		}
	}
	return false
}

// Scan returns the notice of the package and of each declared name, field and interface method of its files, in source
// order, exactly as staticcheck attaches them; a name may appear twice, and its last notice counts.
func Scan(files []*ast.File) (pkg string, entries []Entry) {
	var docs []*ast.CommentGroup
	for _, f := range files {
		docs = append(docs, f.Doc)
	}
	pkg = notice(docs)
	docs = docs[:0]
	var names []*ast.Ident
	attach := func(names []*ast.Ident, docs []*ast.CommentGroup) {
		if text := notice(docs); text != "" {
			for _, name := range names {
				entries = append(entries, Entry{name, text})
			}
		}
	}
	members := func(list *ast.FieldList) {
		for _, field := range list.List {
			attach(field.Names, []*ast.CommentGroup{field.Doc})
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			descend := false
			switch n := n.(type) {
			case nil, *ast.File:
				return true
			case *ast.GenDecl:
				if n.Tok != token.TYPE && n.Tok != token.CONST && n.Tok != token.VAR {
					return false
				}
				docs = append(docs, n.Doc)
				for _, spec := range n.Specs {
					switch spec := spec.(type) {
					case *ast.ValueSpec:
						names = append(names, spec.Names...)
					case *ast.TypeSpec:
						names = append(names, spec.Name)
					}
				}
				descend = true
			case *ast.FuncDecl:
				docs, names = append(docs, n.Doc), []*ast.Ident{n.Name}
			case *ast.TypeSpec:
				docs, names, descend = append(docs, n.Doc), []*ast.Ident{n.Name}, true
			case *ast.ValueSpec:
				docs, names = append(docs, n.Doc), n.Names
			case *ast.StructType:
				members(n.Fields)
				return false
			case *ast.InterfaceType:
				members(n.Methods)
				return false
			default:
				return false
			}
			if len(names) == 0 || len(docs) == 0 {
				return descend
			}
			attach(names, docs)
			docs, names = docs[:0], nil
			return descend
		})
	}
	return pkg, entries
}

// Object is one deprecated object of a package: its object path, its name and its notice.
type Object struct{ Path, Name, Message string }

// Page is the fact a package exports when it deprecates something: its own notice, and its deprecated objects that
// another package can name.
type Page struct {
	Package string
	Objects []Object
}

// AFact marks Page as a fact.
func (*Page) AFact() {}

// Analyzer exports the Page of each package and results in the Lookup that answers from the pages.
var Analyzer = &analysis.Analyzer{
	Name:       "deprecated",
	Doc:        "find the objects and packages a doc comment marks as deprecated",
	Run:        run,
	FactTypes:  []analysis.Fact{(*Page)(nil)},
	ResultType: reflect.TypeFor[*Lookup](),
}

type page struct {
	notice string
	all    []Object
	named  map[string][]Object
}

// Lookup answers whether an object or a package is deprecated, reading a package's page when first asked about it,
// through the pass of Analyzer.
type Lookup struct {
	pass  *analysis.Pass
	own   map[types.Object]string
	self  string
	mu    sync.Mutex
	pages map[*types.Package]*page
}

func run(pass *analysis.Pass) (any, error) {
	l := &Lookup{pass: pass, own: map[types.Object]string{}, pages: map[*types.Package]*page{}}
	pkg, entries := Scan(pass.Files)
	if pass.Pkg.Path() != "syscall" {
		l.self = pkg
	}
	enc, paths := new(objectpath.Encoder), map[objectpath.Path]Object{}
	for _, e := range entries {
		obj := pass.TypesInfo.ObjectOf(e.Name)
		if obj == nil {
			continue
		}
		l.own[obj] = e.Message
		if path, err := enc.For(obj); err == nil {
			paths[path] = Object{string(path), obj.Name(), e.Message}
		}
	}
	if l.self == "" && len(paths) == 0 {
		return l, nil
	}
	fact := &Page{Package: l.self}
	for _, o := range paths {
		fact.Objects = append(fact.Objects, o)
	}
	slices.SortFunc(fact.Objects, func(a, b Object) int { return strings.Compare(a.Path, b.Path) })
	pass.ExportPackageFact(fact)
	return l, nil
}

func (l *Lookup) page(pkg *types.Package) *page {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, ok := l.pages[pkg]
	if ok {
		return p
	}
	p = &page{named: map[string][]Object{}}
	var fact Page
	if l.pass.ImportPackageFact(pkg, &fact) {
		p.notice, p.all = fact.Package, fact.Objects
		for _, o := range fact.Objects {
			p.named[o.Name] = append(p.named[o.Name], o)
		}
	}
	l.pages[pkg] = p
	return p
}

// Object returns the notice of a deprecated object: one this package declares, or the very object a page's path
// names in the package that declares it.
func (l *Lookup) Object(obj types.Object) (string, bool) {
	if obj.Pkg() == l.pass.Pkg {
		text, ok := l.own[obj]
		return text, ok
	}
	p := l.page(obj.Pkg())
	for _, o := range check.Pick(p.named[obj.Name()], p.all) {
		if found, err := objectpath.Object(obj.Pkg(), objectpath.Path(o.Path)); err == nil && found == obj {
			return o.Message, true
		}
	}
	return "", false
}

// Package returns the notice of a deprecated package.
func (l *Lookup) Package(pkg *types.Package) (string, bool) {
	if pkg == l.pass.Pkg {
		return l.self, l.self != ""
	}
	p := l.page(pkg)
	return p.notice, p.notice != ""
}

// Objects returns every deprecated object a page names in a package, resolved there; the oracle compares it with
// the facts of upstream.
func (l *Lookup) Objects(pkg *types.Package) map[types.Object]string {
	if pkg == l.pass.Pkg {
		return l.own
	}
	out := map[types.Object]string{}
	for _, o := range l.page(pkg).all {
		if found, err := objectpath.Object(pkg, objectpath.Path(o.Path)); err == nil {
			out[found] = o.Message
		}
	}
	return out
}
