// Package reach narrows a package selection to the tests whose static call graph reaches a declaration whose hash
// changed between base and head; what it cannot see through widens the answer to whole packages.
package reach

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"hash/fnv"
	"io"
	"maps"
	"math/bits"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/test/recovery"
)

// Kind says which part of a package a file belongs to: its library files, its in-package tests or its external tests.
type Kind int

// The file kinds. An external test file lives in the namespace of the package path plus "_test".
const (
	Lib Kind = iota
	Test
	XTest
)

// File is one Go source file of a package.
type File struct {
	Name string
	Kind Kind
	Src  []byte
}

// Pkg is a package of the repository at the head: its import path and its files, test files included.
type Pkg struct {
	Path  string
	Files []File
}

// Change is one changed file of a package; Base is nil for an added file and Head for a deleted one.
type Change struct {
	Pkg        string
	Kind       Kind
	Name       string
	Base, Head []byte
}

// Source locates a package outside the repository: its directory and the names of its non-test Go files.
type Source struct {
	Dir   string
	Files []string
}

// Fact is what the analysis keeps of a package outside the repository besides its types: its imports, the method
// names of its interfaces, the method names of its unnamed interfaces and whether it looks methods up by name.
type Fact struct {
	Imports []string `json:"imports,omitempty"`
	Ifaces  []string `json:"ifaces,omitempty"`
	Anon    []string `json:"anon,omitempty"`
	Dynamic bool     `json:"dynamic,omitempty"`
}

// Facts stores the Fact of an outside package under a key that changes with the package content.
type Facts interface {
	Load(key string) (Fact, bool)
	Store(key string, f Fact)
}

// Input is everything Analyze needs: Ext locates an outside package by import path, Export names its compiled export
// data (used instead of its source, with Facts), Universe lists the packages to decide, Exec marks a changed binary file.
type Input struct {
	Pkgs     []Pkg
	Ext      func(importPath string) *Source
	Export   func(importPath string) string
	Facts    Facts
	Changes  []Change
	Universe []string
	Exec     bool
	Explain  bool
	Wild     map[string]string
}

// Plan is the answer: Whole maps a package to why all its tests run, Tests the tests of the others, Build the
// packages to compile only, Untyped the packages that did not type-check, which makes the plan unsafe.
type Plan struct {
	Whole   map[string]string
	Tests   map[string][]string
	Build   []string
	Changed int
	Untyped []string
	Why     map[string][]string
}

type icall struct {
	name  string
	iface *types.Interface
}

type node struct {
	id, ns, pkg string
	idx         int32
	method      string
	fn          *types.Func
	root, test  bool
	tmain       bool
	isVar       bool
	execUse     bool
	isFunc      bool
	dynamic     bool
	hash, sig   uint64
	decl        ast.Node
	fi          *fileInfo
	deps        []string
	icalls      []icall
	exts        []string
	callable    int8
}

type fileInfo struct {
	pkg       string
	ns        string
	kind      Kind
	file      *ast.File
	nodes     []*node
	imports   []string
	unsafe    bool
	generated bool
	failed    bool
	initHash  []uint64
	importSet []string
	extra     []uint64
	aliases   map[string]bool
	linkname  bool
}

func ns(pkg string, k Kind) string {
	if k == XTest {
		return pkg + "_test"
	}
	return pkg
}

func parse(fset *token.FileSet, pkg string, f File, wantHash bool) *fileInfo {
	fi := &fileInfo{pkg: pkg, ns: ns(pkg, f.Kind), kind: f.Kind, aliases: map[string]bool{}}
	file, err := parser.ParseFile(fset, f.Name, f.Src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil || file == nil {
		fi.failed = true
		return fi
	}
	fi.file = file
	var tf *token.File
	if wantHash {
		tf = fset.File(file.Pos())
	}
	text := func(a, b token.Pos) []byte { return f.Src[tf.Offset(a):tf.Offset(b)] }
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			t := c.Text
			if strings.HasPrefix(t, "//go:linkname") || strings.HasPrefix(t, "//go:embed") || strings.HasPrefix(t, "//go:cgo") {
				fi.unsafe = true
			}
			if strings.HasPrefix(t, "//go:linkname") {
				fi.linkname = true
			}
			if wantHash && (strings.HasPrefix(t, "//go:") || strings.HasPrefix(t, "// +build") || strings.HasPrefix(t, "//line ") || inExample(file, c.Pos())) {
				fi.extra = append(fi.extra, tokenHash([]byte(strconv.Quote(t))))
			}
			if strings.HasPrefix(t, "// Code generated") && strings.Contains(t, "DO NOT EDIT") && c.Pos() < file.Package {
				fi.generated = true
			}
		}
	}
	for _, im := range file.Imports {
		p := strings.Trim(im.Path.Value, "\"`")
		fi.imports = append(fi.imports, p)
		name := ""
		if im.Name != nil {
			name = im.Name.Name
		}
		if p == "unsafe" || p == "C" || name == "." {
			fi.unsafe = true
		}
		if wantHash && p == "C" && im.Doc != nil {
			fi.extra = append(fi.extra, tokenHash([]byte(strconv.Quote(im.Doc.Text()))))
		}
		if wantHash && p == "C" && im.Doc == nil {
			for _, d := range file.Decls {
				if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT && g.Doc != nil && g.Pos() <= im.Pos() && im.End() <= g.End() {
					fi.extra = append(fi.extra, tokenHash([]byte(strconv.Quote(g.Doc.Text()))))
				}
			}
		}
		switch {
		case name != "" && name != "_" && name != ".":
			fi.aliases[name] = true
		default:
			fi.aliases[path.Base(p)] = true
			fi.aliases[path.Base(path.Dir(p))] = true
			fi.aliases[strings.TrimPrefix(path.Base(p), "go-")] = true
		}
		if wantHash && name == "_" {
			fi.importSet = append(fi.importSet, "_ "+p)
		}
	}
	add := func(n *node) {
		n.fi = fi
		fi.nodes = append(fi.nodes, n)
	}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			var h, sig uint64
			if wantHash {
				h = tokenHash(text(d.Pos(), d.End()))
				sig = h
				if d.Body != nil {
					sig = tokenHash(text(d.Pos(), d.Body.Lbrace))
				}
			}
			n := &node{ns: fi.ns, pkg: pkg, hash: h, sig: sig, decl: d, isFunc: true}
			n.id = fi.ns + "|" + d.Name.Name
			switch {
			case d.Recv != nil && len(d.Recv.List) == 1:
				n.method = d.Name.Name
				n.id = fi.ns + "|" + recvName(d.Recv.List[0].Type) + "." + d.Name.Name
			case d.Name.Name == "init" || d.Name.Name == "_":
				n.root, n.id = true, ""
				if wantHash {
					fi.initHash = append(fi.initHash, n.hash)
				}
			case d.Recv == nil && f.Kind != Lib && d.Name.Name == "TestMain":
				n.tmain = true
			case d.Recv == nil && f.Kind != Lib && isTest(d.Name.Name):
				n.test = true
			}
			add(n)
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			var whole uint64
			if wantHash && d.Tok == token.CONST {
				whole = tokenHash(text(d.Pos(), d.End()))
			}
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					var h uint64
					if wantHash {
						h = tokenHash(text(s.Pos(), s.End()))
					}
					n := &node{ns: fi.ns, pkg: pkg, id: fi.ns + "|" + s.Name.Name, hash: h, sig: h, decl: s}
					add(n)
				case *ast.ValueSpec:
					var h uint64
					if wantHash {
						if d.Tok == token.CONST {
							h = whole
						} else {
							h = tokenHash(text(s.Pos(), s.End()))
						}
					}
					call := false
					if d.Tok == token.VAR {
						for _, v := range s.Values {
							ast.Inspect(v, func(x ast.Node) bool {
								if _, ok := x.(*ast.CallExpr); ok {
									call = true
								}
								return !call
							})
						}
					}
					for i, nm := range s.Names {
						n := &node{ns: fi.ns, pkg: pkg, id: fi.ns + "|" + nm.Name, hash: h, sig: h, decl: s, isVar: d.Tok == token.VAR}
						n.root = call && d.Tok == token.VAR
						if nm.Name == "_" {
							n.id = ""
							if n.root && wantHash {
								fi.initHash = append(fi.initHash, h)
							}
						}
						if i > 0 && len(s.Values) != len(s.Names) {
							n.decl = nil
						}
						add(n)
					}
				}
			}
		}
	}
	return fi
}

func inExample(file *ast.File, pos token.Pos) bool {
	for _, d := range file.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && strings.HasPrefix(fd.Name.Name, "Example") && fd.Pos() <= pos && pos <= fd.End() {
			return true
		}
	}
	return false
}

func isTest(name string) bool {
	for _, p := range []string{"Test", "Example", "Fuzz"} {
		if rest, ok := strings.CutPrefix(name, p); ok {
			r, _ := utf8.DecodeRuneInString(rest)
			return rest == "" || !unicode.IsLower(r)
		}
	}
	return false
}

func recvName(e ast.Expr) string {
	for {
		switch v := e.(type) {
		case *ast.StarExpr:
			e = v.X
		case *ast.ParenExpr:
			e = v.X
		case *ast.IndexExpr:
			e = v.X
		case *ast.IndexListExpr:
			e = v.X
		case *ast.Ident:
			return v.Name
		default:
			return "?"
		}
	}
}

func tokenHash(src []byte) uint64 {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)
	h := fnv.New64a()
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return h.Sum64()
		}
		h.Write([]byte(tok.String()))
		h.Write([]byte{0})
		h.Write([]byte(lit))
		h.Write([]byte{1})
	}
}

type extInfo struct {
	imports []string
	ifaces  map[string]bool
	dynamic bool
}

type analysis struct {
	in           Input
	fset         *token.FileSet
	repo         map[string]*Pkg
	heads        map[string][]*fileInfo
	nodes        map[string]*node
	byName       map[string][]string
	rev          map[string][]string
	ifaceUsers   map[string][]*node
	extUsers     map[string][]string
	dynUsers     []string
	flagged      map[string]string
	tests        map[string][]string
	self         map[string]string
	closures     map[string]map[string]bool
	imports      map[string][]string
	libImps      map[string][]string
	diff         diff
	done         map[string]*types.Package
	busy         map[string]bool
	libBusy      map[string]bool
	lib          map[string]*types.Package
	mixed        bool
	infos        map[string]*types.Info
	typeErrs     map[string]int
	ext          map[string]*extInfo
	extIfaces    map[string][]*types.Interface
	anon         map[string]bool
	vars         map[string]map[string]bool
	nameUsers    map[string][]string
	nameToExts   map[string][]string
	idToIdx      map[string]int32
	idxToID      []string
	nodeList     []*node
	revOff       []int32
	revEdges     []int32
	csrReady     bool
	cbMemo       map[string]map[string]bool
	impl         map[icall]map[string]bool
	types        []*types.Named
	embedders    map[*types.Named][]*types.Named
	gc           types.Importer
	exportFailed bool
}

// Analyze returns the plan for the changes.
func Analyze(in Input) Plan {
	if in.Export != nil {
		if pl, ok := analyze(in); ok {
			return pl
		}
		in.Export = nil
	}
	pl, _ := analyze(in)
	return pl
}

func analyze(in Input) (Plan, bool) {
	a := &analysis{in: in, fset: token.NewFileSet(), repo: map[string]*Pkg{}, heads: map[string][]*fileInfo{}, nodes: map[string]*node{},
		byName: map[string][]string{}, rev: map[string][]string{}, ifaceUsers: map[string][]*node{}, extUsers: map[string][]string{},
		flagged: map[string]string{}, tests: map[string][]string{}, self: map[string]string{}, closures: map[string]map[string]bool{},
		imports: map[string][]string{}, libImps: map[string][]string{}, done: map[string]*types.Package{}, busy: map[string]bool{}, libBusy: map[string]bool{}, lib: map[string]*types.Package{},
		infos: map[string]*types.Info{}, typeErrs: map[string]int{}, ext: map[string]*extInfo{}, extIfaces: map[string][]*types.Interface{},
		anon: map[string]bool{}, nameUsers: map[string][]string{}, nameToExts: map[string][]string{}, cbMemo: map[string]map[string]bool{}, impl: map[icall]map[string]bool{}}
	for i := range in.Pkgs {
		a.repo[in.Pkgs[i].Path] = &in.Pkgs[i]
	}
	if err, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface); ok {
		a.extIfaces["Error"] = append(a.extIfaces["Error"], err)
	}
	if in.Export != nil {
		a.gc = importer.ForCompiler(a.fset, "gc", func(path string) (io.ReadCloser, error) {
			if f := in.Export(path); f != "" {
				return os.Open(filepath.Clean(f))
			}
			return nil, os.ErrNotExist
		})
	}
	a.parseHeads()
	a.diff = a.changedSet()
	a.typecheck()
	if a.exportFailed {
		return Plan{}, false
	}
	a.link()
	return a.plan(), true
}

func (a *analysis) parseHeads() {
	type parseJob struct {
		pkg  string
		file File
	}
	total := 0
	for i := range a.in.Pkgs {
		total += len(a.in.Pkgs[i].Files)
	}
	if total == 0 {
		return
	}
	jobs := make([]parseJob, 0, total)
	for i := range a.in.Pkgs {
		p := &a.in.Pkgs[i]
		for _, f := range p.Files {
			jobs = append(jobs, parseJob{pkg: p.Path, file: f})
		}
	}
	results := make([]*fileInfo, len(jobs))
	workers := min(max(runtime.GOMAXPROCS(0), 1), 16, len(jobs))
	if workers == 1 {
		for i, j := range jobs {
			results[i] = parse(a.fset, j.pkg, j.file, false)
		}
	} else {
		var next atomic.Int64
		var wg recovery.Group
		for range workers {
			wg.Spawn(func() {
				for {
					idx := int(next.Add(1) - 1)
					if idx >= len(jobs) {
						return
					}
					j := jobs[idx]
					results[idx] = parse(a.fset, j.pkg, j.file, false)
				}
			})
		}
		wg.Wait()
	}
	seenLibImp := map[string]map[string]bool{}
	for i, fi := range results {
		j := jobs[i]
		pkgPath := j.pkg
		a.heads[pkgPath] = append(a.heads[pkgPath], fi)
		if fi.failed {
			a.flagged[pkgPath] = "a file does not parse"
			continue
		}
		if fi.unsafe {
			a.flagged[pkgPath] = "unsafe, linkname, cgo, embed or a dot import"
		}
		if fi.generated {
			a.flagged[pkgPath] = "generated code"
		}
		for _, ip := range fi.imports {
			a.imports[pkgPath] = append(a.imports[pkgPath], ip)
			if j.file.Kind == Lib {
				seen := seenLibImp[pkgPath]
				if seen == nil {
					seen = map[string]bool{}
					seenLibImp[pkgPath] = seen
				}
				if !seen[ip] {
					seen[ip] = true
					a.libImps[pkgPath] = append(a.libImps[pkgPath], ip)
				}
			}
		}
		for _, n := range fi.nodes {
			if n.id == "" {
				n.id = n.ns + "|#" + strconv.Itoa(len(a.nodes))
			}
			a.nodes[n.id] = n
			if n.method != "" {
				a.byName[n.method] = append(a.byName[n.method], n.id)
			}
			if n.test {
				a.tests[pkgPath] = append(a.tests[pkgPath], n.id)
			}
		}
	}
}

func (a *analysis) Import(p string) (*types.Package, error) {
	if p == "unsafe" {
		return types.Unsafe, nil
	}
	if t, ok := a.done[p]; ok {
		return t, nil
	}
	if a.busy[p] {
		if rp, ok := a.repo[p]; ok && !a.libBusy[p] {
			return a.checkLib(rp), nil
		}
		return nil, os.ErrInvalid
	}
	a.busy[p] = true
	defer delete(a.busy, p)
	if rp, ok := a.repo[p]; ok {
		return a.checkRepo(rp, false), nil
	}
	if a.gc != nil {
		for _, q := range []string{p, "vendor/" + p} {
			if f := a.in.Export(q); f != "" {
				return a.importExport(p, q, f)
			}
		}
	}
	if a.in.Ext != nil {
		for _, q := range []string{p, "vendor/" + p} {
			if src := a.in.Ext(q); src != nil {
				return a.checkExt(p, src), nil
			}
		}
	}
	return nil, os.ErrNotExist
}

func (a *analysis) importExport(p, q, file string) (*types.Package, error) {
	tp, err := a.gc.Import(q)
	if err != nil || tp == nil {
		a.exportFailed = true
		return nil, os.ErrInvalid
	}
	a.done[p] = tp
	fact, ok := Fact{}, false
	if a.in.Facts != nil {
		fact, ok = a.in.Facts.Load(file)
	}
	if !ok {
		src := a.in.Ext(q)
		if src == nil {
			a.exportFailed = true
			return nil, os.ErrInvalid
		}
		fact = scanFiles(p, parseExt(a.fset, src))
		if a.in.Facts != nil {
			a.in.Facts.Store(file, fact)
		}
	}
	ei := &extInfo{ifaces: map[string]bool{}, imports: fact.Imports, dynamic: fact.Dynamic}
	for _, nm := range fact.Ifaces {
		ei.ifaces[nm] = true
	}
	for _, nm := range fact.Anon {
		a.anon[nm] = true
	}
	a.ext[p] = ei
	covered := a.collectIfaces(tp)
	for nm := range ei.ifaces {
		if !covered[nm] {
			a.anon[nm] = true
		}
	}
	for _, ip := range fact.Imports {
		if ip != "C" && ip != "unsafe" {
			if _, err := a.Import(ip); err != nil && a.exportFailed {
				return nil, os.ErrInvalid
			}
		}
	}
	return tp, nil
}

func (a *analysis) collectIfaces(tp *types.Package) map[string]bool {
	covered := map[string]bool{}
	for _, nm := range tp.Scope().Names() {
		tn, ok := tp.Scope().Lookup(nm).(*types.TypeName)
		if !ok {
			continue
		}
		if it, ok := tn.Type().Underlying().(*types.Interface); ok && !tn.IsAlias() {
			for i := 0; i < it.NumMethods(); i++ {
				a.extIfaces[it.Method(i).Name()] = append(a.extIfaces[it.Method(i).Name()], it)
				covered[it.Method(i).Name()] = true
			}
		}
	}
	return covered
}

func parseExt(fset *token.FileSet, src *Source) []*ast.File {
	var files []*ast.File
	for _, n := range src.Files {
		raw, err := os.ReadFile(filepath.Clean(filepath.Join(src.Dir, n)))
		if err != nil {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(src.Dir, n), raw, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		files = append(files, f)
	}
	return files
}

func scanFiles(p string, files []*ast.File) Fact {
	seen := map[string]bool{}
	anon := map[string]bool{}
	imports := map[string]bool{}
	var fact Fact
	pkgName := ""
	for _, f := range files {
		if pkgName == "" {
			pkgName = f.Name.Name
		}
		for _, im := range f.Imports {
			imports[strings.Trim(im.Path.Value, "\"`")] = true
		}
		named := map[*ast.InterfaceType]bool{}
		ast.Inspect(f, func(x ast.Node) bool {
			switch v := x.(type) {
			case *ast.TypeSpec:
				if it, ok := v.Type.(*ast.InterfaceType); ok {
					named[it] = true
				}
			case *ast.InterfaceType:
				for _, m := range v.Methods.List {
					for _, nm := range m.Names {
						seen[nm.Name] = true
						if !named[v] {
							anon[nm.Name] = true
						}
					}
				}
			case *ast.CallExpr:
				if s, ok := v.Fun.(*ast.SelectorExpr); ok && p != "reflect" && (s.Sel.Name == "MethodByName" || s.Sel.Name == "Method" && len(v.Args) == 1) {
					fact.Dynamic = true
				}
			}
			return true
		})
	}
	fact.Imports = slices.Sorted(maps.Keys(imports))
	fact.Ifaces = slices.Sorted(maps.Keys(seen))
	fact.Anon = slices.Sorted(maps.Keys(anon))
	return fact
}

func (a *analysis) checkLib(p *Pkg) *types.Package {
	if t, ok := a.lib[p.Path]; ok {
		return t
	}
	a.libBusy[p.Path] = true
	defer delete(a.libBusy, p.Path)
	var files []*ast.File
	for _, fi := range a.heads[p.Path] {
		if fi.file != nil && fi.kind == Lib {
			files = append(files, fi.file)
		}
	}
	conf := types.Config{Importer: a, FakeImportC: true, IgnoreFuncBodies: true, Error: func(error) { a.typeErrs[p.Path]++ }}
	tp, _ := conf.Check(p.Path, a.fset, files, nil)
	a.lib[p.Path] = tp
	a.mixed = true
	return tp
}

func (a *analysis) checkRepo(p *Pkg, xtest bool) *types.Package {
	pkgPath := p.Path
	if xtest {
		pkgPath += "_test"
	}
	var files []*ast.File
	var infos []*fileInfo
	for _, fi := range a.heads[p.Path] {
		if fi.file != nil && (fi.kind == XTest) == xtest {
			files = append(files, fi.file)
			infos = append(infos, fi)
		}
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: a, FakeImportC: true, Error: func(error) { a.typeErrs[p.Path]++ }}
	tp, _ := conf.Check(pkgPath, a.fset, files, info)
	a.infos[pkgPath] = info
	a.done[pkgPath] = tp
	for _, fi := range infos {
		for _, n := range fi.nodes {
			if n.method != "" {
				if d, ok := n.decl.(*ast.FuncDecl); ok {
					n.fn, _ = info.Defs[d.Name].(*types.Func)
				}
			}
		}
	}
	return tp
}

func (a *analysis) checkExt(p string, src *Source) *types.Package {
	files := parseExt(a.fset, src)
	fact := scanFiles(p, files)
	ei := &extInfo{ifaces: map[string]bool{}, imports: fact.Imports, dynamic: fact.Dynamic}
	for _, nm := range fact.Ifaces {
		ei.ifaces[nm] = true
	}
	for _, nm := range fact.Anon {
		a.anon[nm] = true
	}
	a.ext[p] = ei
	conf := types.Config{Importer: a, FakeImportC: true, IgnoreFuncBodies: true, Error: func(error) {}}
	tp, _ := conf.Check(p, a.fset, files, nil)
	a.done[p] = tp
	if tp != nil {
		a.collectIfaces(tp)
	}
	return tp
}

func (a *analysis) typecheck() {
	for _, p := range a.in.Pkgs {
		if _, err := a.Import(p.Path); err != nil {
			a.typeErrs[p.Path]++
		}
	}
	for i := range a.in.Pkgs {
		p := &a.in.Pkgs[i]
		if slices.ContainsFunc(p.Files, func(f File) bool { return f.Kind == XTest }) {
			a.checkRepo(p, true)
		}
	}
}

func (a *analysis) isRepo(pkgPath string) bool {
	return a.repo[strings.TrimSuffix(pkgPath, "_test")] != nil
}

func named(t types.Type) *types.Named {
	for {
		switch v := t.(type) {
		case *types.Pointer:
			t = v.Elem()
		case *types.Alias:
			t = types.Unalias(v)
		case *types.Named:
			return v.Origin()
		default:
			return nil
		}
	}
}

func (a *analysis) typeEdge(n *node, t types.Type) {
	if nt := named(t); nt != nil && nt.Obj().Pkg() != nil && nt.Obj().Parent() == nt.Obj().Pkg().Scope() {
		a.dep(n, nt.Obj().Pkg().Path()+"|"+nt.Obj().Name())
	}
}

func (a *analysis) dep(n *node, id string) {
	if _, ok := a.nodes[id]; ok && !slices.Contains(n.deps, id) {
		n.deps = append(n.deps, id)
	}
}

var reflective = map[string]bool{"text/template.Execute": true, "text/template.ExecuteTemplate": true, "html/template.Execute": true, "html/template.ExecuteTemplate": true,
	"net/rpc.Register": true, "net/rpc.RegisterName": true, "plugin.Lookup": true}

var spawns = map[string]bool{"Command": true, "CommandContext": true, "Start": true, "Run": true, "Output": true, "CombinedOutput": true}

func (a *analysis) use(n *node, obj types.Object) {
	if obj.Pkg() == nil {
		return
	}
	pkgPath := obj.Pkg().Path()
	id := ""
	switch o := obj.(type) {
	case *types.Func:
		o = o.Origin()
		sig, _ := o.Type().(*types.Signature)
		if sig != nil && sig.Recv() != nil {
			nt := named(sig.Recv().Type())
			if nt == nil {
				return
			}
			id = pkgPath + "|" + nt.Obj().Name() + "." + o.Name()
		} else {
			id = pkgPath + "|" + o.Name()
		}
	case *types.Var:
		if o.IsField() || o.Parent() != o.Pkg().Scope() {
			return
		}
		id = pkgPath + "|" + o.Name()
	case *types.Const, *types.TypeName:
		if obj.Parent() != obj.Pkg().Scope() {
			return
		}
		id = pkgPath + "|" + obj.Name()
	default:
		return
	}
	if a.isRepo(pkgPath) {
		a.dep(n, id)
		return
	}
	if n.isFunc && (pkgPath == "os/exec" && spawns[obj.Name()] || pkgPath == "os" && obj.Name() == "StartProcess") {
		n.execUse = true
	}
	if reflective[pkgPath+"."+obj.Name()] {
		n.dynamic = true
	}
	if !slices.Contains(n.exts, pkgPath) {
		n.exts = append(n.exts, pkgPath)
	}
}

type ifaceHit struct {
	name string
	n    *node
}

type nameHit struct {
	name string
	id   string
}

type linkOut struct {
	ifaceHits []ifaceHit
	nameHits  []nameHit
}

func (a *analysis) selection(n *node, sel *types.Selection, out *linkOut) {
	t := sel.Recv()
	a.typeEdge(n, t)
	idx := sel.Index()
	for k := 0; k < len(idx)-1; k++ {
		for {
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
				continue
			}
			break
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok || idx[k] >= st.NumFields() {
			break
		}
		t = st.Field(idx[k]).Type()
		a.typeEdge(n, t)
	}
	fn, ok := sel.Obj().(*types.Func)
	if !ok {
		return
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return
	}
	if it, isIface := sig.Recv().Type().Underlying().(*types.Interface); isIface {
		n.icalls = append(n.icalls, icall{fn.Name(), it})
		out.ifaceHits = append(out.ifaceHits, ifaceHit{fn.Name(), n})
	}
}

func (a *analysis) assertUse(n *node, e ast.Expr, info *types.Info, out *linkOut) {
	if it, ok := e.(*ast.InterfaceType); ok {
		for _, m := range it.Methods.List {
			for _, nm := range m.Names {
				out.nameHits = append(out.nameHits, nameHit{nm.Name, n.id})
			}
		}
		return
	}
	var id *ast.Ident
	switch v := e.(type) {
	case *ast.Ident:
		id = v
	case *ast.SelectorExpr:
		id = v.Sel
	default:
		return
	}
	tn, ok := info.Uses[id].(*types.TypeName)
	if !ok {
		return
	}
	it, ok := tn.Type().Underlying().(*types.Interface)
	if !ok {
		return
	}
	for i := range it.NumMethods() {
		name := it.Method(i).Name()
		n.icalls = append(n.icalls, icall{name, it})
		out.ifaceHits = append(out.ifaceHits, ifaceHit{name, n})
	}
}

func (a *analysis) link() {
	type linkJob struct {
		n    *node
		info *types.Info
	}
	jobs := make([]linkJob, 0, len(a.nodes))
	for _, n := range a.nodes {
		if n.decl == nil || n.fi == nil {
			continue
		}
		info := a.infos[ns(n.pkg, n.fi.kind)]
		if info == nil {
			continue
		}
		jobs = append(jobs, linkJob{n: n, info: info})
	}
	walkNode := func(j linkJob, out *linkOut) {
		n, info := j.n, j.info
		ast.Inspect(n.decl, func(x ast.Node) bool {
			switch v := x.(type) {
			case *ast.Ident:
				if obj := info.Uses[v]; obj != nil {
					a.use(n, obj)
				}
			case *ast.SelectorExpr:
				if sel := info.Selections[v]; sel != nil {
					a.selection(n, sel, out)
				}
			case *ast.CallExpr:
				if s, ok := v.Fun.(*ast.SelectorExpr); ok && (s.Sel.Name == "MethodByName" || s.Sel.Name == "Method" && len(v.Args) == 1) {
					n.dynamic = true
				}
			case *ast.TypeAssertExpr:
				if v.Type != nil {
					a.assertUse(n, v.Type, info, out)
				}
			case *ast.CaseClause:
				for _, e := range v.List {
					a.assertUse(n, e, info, out)
				}
			}
			return true
		})
	}
	if len(jobs) > 0 {
		workers := min(max(runtime.GOMAXPROCS(0), 1), 8, len(jobs))
		outs := make([]linkOut, workers)
		if workers == 1 {
			for _, j := range jobs {
				walkNode(j, &outs[0])
			}
		} else {
			var next atomic.Int64
			var wg recovery.Group
			for w := range workers {
				wg.Spawn(func() {
					out := &outs[w]
					for {
						idx := int(next.Add(1) - 1)
						if idx >= len(jobs) {
							return
						}
						walkNode(jobs[idx], out)
					}
				})
			}
			wg.Wait()
		}
		seenIface := map[ifaceHit]bool{}
		for w := range outs {
			for _, h := range outs[w].ifaceHits {
				if !seenIface[h] {
					seenIface[h] = true
					a.ifaceUsers[h.name] = append(a.ifaceUsers[h.name], h.n)
				}
			}
			for _, h := range outs[w].nameHits {
				a.nameUsers[h.name] = append(a.nameUsers[h.name], h.id)
			}
		}
		for _, j := range jobs {
			n := j.n
			for _, d := range n.deps {
				a.rev[d] = append(a.rev[d], n.id)
			}
			for _, e := range n.exts {
				a.extUsers[e] = append(a.extUsers[e], n.id)
			}
			if n.dynamic {
				a.dynUsers = append(a.dynUsers, n.id)
			}
		}
	}
	for e := range a.extUsers {
		for name := range a.callbackNames(e) {
			a.nameToExts[name] = append(a.nameToExts[name], e)
		}
	}
	a.buildCSR()
}

// buildCSR assigns dense int32 IDs to all known nodes and packs reverse edges into flat CSR slices.
func (a *analysis) buildCSR() {
	idToIdx := make(map[string]int32, len(a.nodes)+len(a.rev))
	idxToID := make([]string, 0, len(a.nodes)+len(a.rev))
	nodeList := make([]*node, 0, len(a.nodes)+len(a.rev))
	intern := func(id string) int32 {
		if idx, ok := idToIdx[id]; ok {
			return idx
		}
		idx := int32(len(idxToID))
		idToIdx[id] = idx
		idxToID = append(idxToID, id)
		n := a.nodes[id]
		if n != nil {
			n.idx = idx
		}
		nodeList = append(nodeList, n)
		return idx
	}
	for id := range a.nodes {
		intern(id)
	}
	totalRev := 0
	for id, users := range a.rev {
		intern(id)
		totalRev += len(users)
		for _, u := range users {
			intern(u)
		}
	}
	revOff := make([]int32, len(idxToID)+1)
	revEdges := make([]int32, totalRev)
	for id, users := range a.rev {
		revOff[idToIdx[id]+1] = int32(len(users))
	}
	for i := 1; i < len(revOff); i++ {
		revOff[i] += revOff[i-1]
	}
	writePos := slices.Clone(revOff[:len(idxToID)])
	for id, users := range a.rev {
		src := idToIdx[id]
		pos := writePos[src]
		for _, u := range users {
			revEdges[pos] = idToIdx[u]
			pos++
		}
		writePos[src] = pos
	}
	a.idToIdx = idToIdx
	a.idxToID = idxToID
	a.nodeList = nodeList
	a.revOff = revOff
	a.revEdges = revEdges
	a.csrReady = true
}

func (a *analysis) callbackNames(p string) map[string]bool {
	if m, ok := a.cbMemo[p]; ok {
		return m
	}
	m := map[string]bool{"Error": true}
	a.cbMemo[p] = m
	if e := a.ext[p]; e != nil {
		for n := range e.ifaces {
			m[n] = true
		}
		for _, q := range e.imports {
			for n := range a.callbackNames(q) {
				m[n] = true
			}
		}
	}
	return m
}

func (a *analysis) embeddersOf(nt *types.Named) []*types.Named {
	if a.embedders == nil {
		a.embedders = map[*types.Named][]*types.Named{}
		a.allTypes()
		for _, t := range a.types {
			if st, ok := t.Underlying().(*types.Struct); ok {
				for i := 0; i < st.NumFields(); i++ {
					if f := st.Field(i); f.Embedded() {
						if e := named(f.Type()); e != nil {
							a.embedders[e] = append(a.embedders[e], t)
						}
					}
				}
			}
		}
	}
	var out []*types.Named
	seen := map[*types.Named]bool{nt: true}
	queue := []*types.Named{nt}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		for _, e := range a.embedders[x] {
			if !seen[e] {
				seen[e] = true
				out = append(out, e)
				queue = append(queue, e)
			}
		}
	}
	return out
}

func (a *analysis) isCallable(n *node) bool {
	if n.callable == 0 {
		n.callable = 2
		if n.fn == nil || a.anon[n.method] || a.mixed {
			n.callable = 1
		} else if sig, ok := n.fn.Type().(*types.Signature); ok && sig.Recv() != nil {
			t := sig.Recv().Type()
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			cands := []types.Type{t}
			if nt := named(t); nt != nil {
				for _, e := range a.embeddersOf(nt) {
					cands = append(cands, e)
				}
			}
		scan:
			for _, it := range a.extIfaces[n.method] {
				for _, c := range cands {
					if types.Implements(c, it) || types.Implements(types.NewPointer(c), it) {
						n.callable = 1
						break scan
					}
				}
			}
		}
	}
	return n.callable == 1
}

type decls struct {
	hash  map[string]uint64
	sig   map[string]uint64
	init  []uint64
	imps  []string
	extra []uint64
	vars  []string
	code  map[string]written
	bad   bool
}

type written struct {
	decl    ast.Node
	aliases map[string]bool
	pkg     string
}

func (a *analysis) declsOf(pkg string, kind Kind, name string, src []byte) decls {
	d := decls{hash: map[string]uint64{}, sig: map[string]uint64{}, code: map[string]written{}}
	if src == nil {
		return d
	}
	fi := parse(token.NewFileSet(), pkg, File{Name: name, Kind: kind, Src: src}, true)
	d.bad = fi.failed
	d.init = fi.initHash
	d.imps = fi.importSet
	d.extra = fi.extra
	for _, n := range fi.nodes {
		if n.isVar {
			d.vars = append(d.vars, strings.TrimPrefix(n.id, n.ns+"|"))
		}
		if n.id == "" {
			continue
		}
		d.hash[n.id], d.sig[n.id] = n.hash, n.sig
		d.code[n.id] = written{n.decl, fi.aliases, pkg}
		if _, ok := a.nodes[n.id]; !ok {
			a.nodes[n.id] = &node{id: n.id, ns: n.ns, pkg: pkg, method: n.method}
			if n.method != "" {
				a.byName[n.method] = append(a.byName[n.method], n.id)
			}
		}
	}
	return d
}

type diff struct {
	changed map[string]bool
	wild    map[string]string
	api     map[string]bool
	writes  effects
}

type effects struct {
	vars    map[string]bool
	process bool
}

func (e *effects) add(o effects) {
	e.process = e.process || o.process
	if len(o.vars) > 0 && e.vars == nil {
		e.vars = map[string]bool{}
	}
	for v := range o.vars {
		e.vars[v] = true
	}
}

func (a *analysis) changedSet() diff {
	changed, wild, api := map[string]bool{}, map[string]string{}, map[string]bool{}
	type side struct{ base, head decls }
	per := map[string]*side{}
	fresh := func() decls {
		return decls{hash: map[string]uint64{}, sig: map[string]uint64{}, code: map[string]written{}}
	}
	vars := map[string]map[string]bool{}
	var code []written
	for _, c := range a.in.Changes {
		s := per[c.Pkg]
		if s == nil {
			s = &side{fresh(), fresh()}
			per[c.Pkg] = s
		}
		for _, x := range []struct {
			into *decls
			src  []byte
		}{{&s.base, c.Base}, {&s.head, c.Head}} {
			d := a.declsOf(c.Pkg, c.Kind, c.Name, x.src)
			if d.bad {
				wild[c.Pkg] = "a changed file does not parse"
			}
			if (c.Base == nil) != (c.Head == nil) && len(d.init) > 0 {
				wild[c.Pkg] = "a file with init or package initializers was added or removed"
			}
			for k, v := range d.hash {
				x.into.hash[k], x.into.sig[k] = v, d.sig[k]
				x.into.code[k] = d.code[k]
			}
			if vars[c.Pkg] == nil {
				vars[c.Pkg] = map[string]bool{}
			}
			for _, v := range d.vars {
				vars[c.Pkg][v] = true
			}
			x.into.init = append(x.into.init, d.init...)
			x.into.imps = append(x.into.imps, d.imps...)
			x.into.extra = append(x.into.extra, d.extra...)
		}
	}
	for p, s := range per {
		slices.Sort(s.base.init)
		slices.Sort(s.head.init)
		slices.Sort(s.base.imps)
		slices.Sort(s.head.imps)
		if !slices.Equal(s.base.init, s.head.init) {
			wild[p] = "init or a package variable initializer changed"
		}
		if !slices.Equal(s.base.imps, s.head.imps) {
			wild[p] = "a blank import changed"
		}
		slices.Sort(s.base.extra)
		slices.Sort(s.head.extra)
		if !slices.Equal(s.base.extra, s.head.extra) {
			wild[p] = "a directive, build constraint, cgo preamble or Example output changed"
		}
		for k, h := range s.head.hash {
			if bh, ok := s.base.hash[k]; !ok || bh != h {
				changed[k] = true
				code = append(code, s.head.code[k])
				if w, ok := s.base.code[k]; ok {
					code = append(code, w)
				}
				if !ok || s.base.sig[k] != s.head.sig[k] || !a.nodes[k].isFunc {
					api[p] = true
				}
			}
		}
		for k := range s.base.hash {
			if _, ok := s.head.hash[k]; !ok {
				changed[k] = true
				api[p] = true
				code = append(code, s.base.code[k])
			}
		}
		if why, ok := a.flagged[p]; ok && len(changed) > 0 {
			for k := range changed {
				if a.nodes[k].pkg == p {
					wild[p] = why
				}
			}
		}
	}
	for k := range changed {
		n := a.nodes[k]
		if n.root {
			wild[n.pkg] = "a package variable initializer changed"
		}
		if n.tmain {
			a.self[n.pkg] = "TestMain changed"
		}
	}
	for _, fi := range a.headsAll() {
		for _, n := range fi.nodes {
			if n.isVar {
				if vars[n.pkg] == nil {
					vars[n.pkg] = map[string]bool{}
				}
				vars[n.pkg][strings.TrimPrefix(n.id, n.ns+"|")] = true
			}
		}
	}
	a.vars = vars
	var writes effects
	for _, w := range code {
		writes.add(a.writes(w))
	}
	return diff{changed, wild, api, writes}
}

func (a *analysis) headsAll() []*fileInfo {
	var out []*fileInfo
	for _, fis := range a.heads {
		out = append(out, fis...)
	}
	return out
}

var inertGlobals = map[string][]string{"io.Discard": nil, "ioutil.Discard": nil, "base64.StdEncoding": nil, "base64.URLEncoding": nil,
	"base64.RawStdEncoding": nil, "base64.RawURLEncoding": nil, "binary.LittleEndian": nil, "binary.BigEndian": nil, "binary.NativeEndian": nil,
	"time.UTC": nil, "time.Local": nil, "os.Stdout": {"Write", "WriteString"}, "os.Stderr": {"Write", "WriteString"}}

func inertGlobal(e ast.Expr, method string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	if !ok {
		return false
	}
	methods, ok := inertGlobals[id.Name+"."+s.Sel.Name]
	return ok && (methods == nil || slices.Contains(methods, method))
}

var stateWriters = map[string]bool{"Setenv": true, "Unsetenv": true, "Clearenv": true, "Chdir": true, "Create": true, "CreateTemp": true, "WriteFile": true,
	"OpenFile": true, "Remove": true, "RemoveAll": true, "Rename": true, "Mkdir": true, "MkdirAll": true, "MkdirTemp": true, "Chmod": true, "Chtimes": true,
	"Symlink": true, "Link": true, "Truncate": true, "Lchown": true, "Chown": true}

func (a *analysis) writes(w written) effects {
	var out effects
	if w.decl == nil {
		return out
	}
	process := func() { out.process = true }
	variable := func(name string) {
		if out.vars == nil {
			out.vars = map[string]bool{}
		}
		out.vars[w.pkg+"|"+name] = true
	}
	pkgVars := a.vars[w.pkg]
	qualified := func(e ast.Expr) bool {
		s, ok := e.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		id, ok := s.X.(*ast.Ident)
		return ok && w.aliases[id.Name]
	}
	root := func(e ast.Expr) (string, bool) {
		for {
			switch v := e.(type) {
			case *ast.Ident:
				return v.Name, true
			case *ast.SelectorExpr:
				if id, ok := v.X.(*ast.Ident); ok && w.aliases[id.Name] {
					return "", true
				}
				e = v.X
			case *ast.IndexExpr:
				e = v.X
			case *ast.IndexListExpr:
				e = v.X
			case *ast.StarExpr:
				e = v.X
			case *ast.ParenExpr:
				e = v.X
			case *ast.CallExpr:
				return "", true
			default:
				return "", false
			}
		}
	}
	mark := func(e ast.Expr) {
		name, ok := root(e)
		switch {
		case !ok:
		case name == "":
			process()
		case pkgVars[name]:
			variable(name)
		}
	}
	ast.Inspect(w.decl, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.AssignStmt:
			if v.Tok != token.DEFINE {
				for _, l := range v.Lhs {
					mark(l)
				}
			}
		case *ast.IncDecStmt:
			mark(v.X)
		case *ast.UnaryExpr:
			if v.Op == token.AND {
				mark(v.X)
			}
		case *ast.CallExpr:
			if s, ok := v.Fun.(*ast.SelectorExpr); ok {
				if id, ok := s.X.(*ast.Ident); ok && id.Name == "os" && stateWriters[s.Sel.Name] {
					process()
				}
				if r, ok := root(s.X); ok {
					switch {
					case pkgVars[r]:
						variable(r)
					case r == "" && qualified(s.X) && !inertGlobal(s.X, s.Sel.Name):
						process()
					}
				}
			}
			for _, arg := range v.Args {
				if id, ok := arg.(*ast.Ident); ok && pkgVars[id.Name] {
					variable(id.Name)
				}
			}
		}
		return true
	})
	return out
}

func (a *analysis) closure(p string) map[string]bool {
	if c, ok := a.closures[p]; ok {
		return c
	}
	c := map[string]bool{p: true}
	queue := slices.Clone(a.imports[p])
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		if c[q] {
			continue
		}
		if _, ok := a.repo[q]; !ok {
			continue
		}
		c[q] = true
		queue = append(queue, a.libImps[q]...)
	}
	a.closures[p] = c
	return c
}

func (a *analysis) plan() Plan {
	changed, wild, api := a.diff.changed, maps.Clone(a.diff.wild), a.diff.api
	writes := a.diff.writes
	writes.add(a.forwardWrites(changed))
	for p, why := range a.in.Wild {
		wild[p] = why
	}
	pl := Plan{Whole: map[string]string{}, Tests: map[string][]string{}, Changed: len(changed), Why: map[string][]string{}}
	for p, n := range a.typeErrs {
		if n > 0 && a.repo[p] != nil {
			pl.Untyped = append(pl.Untyped, p)
		}
	}
	slices.Sort(pl.Untyped)
	if !a.csrReady {
		a.buildCSR()
	}
	idToIdx := a.idToIdx
	idxToID := a.idxToID
	nodeList := a.nodeList
	revOff := a.revOff
	revEdges := a.revEdges
	intern := func(id string) int32 {
		if idx, ok := idToIdx[id]; ok {
			return idx
		}
		idx := int32(len(idxToID))
		idToIdx[id] = idx
		idxToID = append(idxToID, id)
		n := a.nodes[id]
		if n != nil {
			n.idx = idx
		}
		nodeList = append(nodeList, n)
		a.idxToID = idxToID
		a.nodeList = nodeList
		return idx
	}
	for id := range changed {
		intern(id)
	}
	words := (len(idxToID) + 63) >> 6
	reachBits := make([]uint64, words)
	var viaIdx []int32
	if a.in.Explain {
		viaIdx = make([]int32, len(idxToID))
		for i := range viaIdx {
			viaIdx[i] = -1
		}
	}
	queue := make([]int32, 0, len(changed))
	cur := int32(-1)
	growBits := func(idx int32) {
		if w := int(idx>>6) + 1; w > len(reachBits) {
			extra := make([]uint64, w-len(reachBits))
			reachBits = append(reachBits, extra...)
			if a.in.Explain {
				for len(viaIdx) <= int(idx) {
					viaIdx = append(viaIdx, -1)
				}
			}
		}
	}
	pushIdx := func(idx int32) {
		growBits(idx)
		w, b := idx>>6, uint64(1)<<(idx&63)
		if reachBits[w]&b == 0 {
			reachBits[w] |= b
			if a.in.Explain {
				viaIdx[idx] = cur
			}
			queue = append(queue, idx)
		}
	}
	push := func(id string) {
		pushIdx(intern(id))
	}
	hasReach := func(id string) bool {
		idx, ok := idToIdx[id]
		if !ok {
			return false
		}
		w := int(idx >> 6)
		if w >= len(reachBits) {
			return false
		}
		return reachBits[w]&(uint64(1)<<(idx&63)) != 0
	}
	hasBit := func(bs []uint64, idx int32) bool {
		w := int(idx >> 6)
		return w < len(bs) && bs[w]&(uint64(1)<<(idx&63)) != 0
	}
	for id := range changed {
		push(id)
	}
	for v := range a.aliasClosure(writes.vars) {
		pkg, name, _ := strings.Cut(v, "|")
		for _, id := range []string{v, pkg + "_test|" + name} {
			if src, ok := idToIdx[id]; ok && int(src)+1 < len(revOff) {
				for _, u := range revEdges[revOff[src]:revOff[src+1]] {
					pushIdx(u)
				}
			}
		}
	}
	dyn := false
	head := 0
	drain := func() {
		for head < len(queue) {
			idx := queue[head]
			head++
			cur = idx
			if int(idx)+1 < len(revOff) {
				for _, u := range revEdges[revOff[idx]:revOff[idx+1]] {
					pushIdx(u)
				}
			}
			n := nodeList[idx]
			if n == nil || n.method == "" {
				continue
			}
			for _, u := range a.ifaceUsers[n.method] {
				if n.fn == nil || u.calls(a, n) {
					pushIdx(u.idx)
				}
			}
			for _, u := range a.nameUsers[n.method] {
				push(u)
			}
			if a.isCallable(n) {
				for _, e := range a.nameToExts[n.method] {
					for _, u := range a.extUsers[e] {
						push(u)
					}
				}
			}
			if !dyn {
				dyn = true
				for _, u := range a.dynUsers {
					push(u)
				}
			}
		}
	}
	drain()
	fromChange := slices.Clone(reachBits)
	if a.in.Exec {
		cur = -1
		for _, n := range nodeList {
			if n != nil && n.execUse {
				pushIdx(n.idx)
			}
		}
		drain()
	}
	rootPkgs := map[string]bool{}
	tmain := map[string]bool{}
	reachPkg := map[string]bool{}
	for w, word := range reachBits {
		base := w << 6
		for word != 0 {
			idx := int32(base + bits.TrailingZeros64(word))
			word &= word - 1
			n := nodeList[idx]
			if n == nil {
				continue
			}
			id := idxToID[idx]
			reachPkg[n.pkg] = true
			if !hasBit(fromChange, idx) {
				continue
			}
			if n.tmain {
				tmain[n.pkg] = true
			}
			if n.root {
				rootPkgs[n.pkg] = true
				if a.in.Explain {
					pl.Why["#roots"] = append(pl.Why["#roots"], id)
					for x := idx; x >= 0; x = viaIdx[x] {
						pl.Why["#root:"+id] = append(pl.Why["#root:"+id], idxToID[x])
					}
				}
			}
		}
	}
	for _, p := range a.in.Universe {
		cl := a.closure(p)
		if why := a.wholeWhy(p, cl, wild, changed, writes, hasReach, reachPkg); why != "" {
			pl.Whole[p] = why
			continue
		}
		all := tmain[p]
		for r := range rootPkgs {
			if cl[r] {
				all = true
			}
		}
		var run []string
		for _, id := range a.tests[p] {
			if all || hasReach(id) {
				run = append(run, strings.TrimPrefix(strings.TrimPrefix(id, p+"_test|"), p+"|"))
			}
		}
		slices.Sort(run)
		pl.Tests[p] = run
		if a.in.Explain {
			for _, t := range run {
				id := p + "|" + t
				if start, ok := idToIdx[id]; ok {
					for x := start; x >= 0; x = viaIdx[x] {
						pl.Why[id] = append(pl.Why[id], idxToID[x])
					}
				}
			}
		}
	}
	built := map[string]bool{}
	for _, p := range a.in.Universe {
		if reachPkg[p] {
			built[p] = true
		}
	}
	for q := range api {
		built[q] = true
		for _, p := range a.in.Universe {
			if a.closure(p)[q] {
				built[p] = true
			}
		}
	}
	for p := range built {
		if len(pl.Tests[p]) == 0 && pl.Whole[p] == "" {
			pl.Build = append(pl.Build, p)
		}
	}
	slices.Sort(pl.Build)
	if a.in.Explain {
		pl.Why["#changed"] = slices.Sorted(keys(changed))
	}
	return pl
}

func (a *analysis) aliasClosure(vars map[string]bool) map[string]bool {
	if len(vars) == 0 {
		return vars
	}
	out := maps.Clone(vars)
	queue := slices.Collect(keys(vars))
	seenNode := map[string]bool{}
	for head := 0; head < len(queue); head++ {
		d := queue[head]
		dn := a.nodes[d]
		if dn == nil || !dn.isVar {
			continue
		}
		for _, nid := range a.rev[d] {
			if seenNode[nid] {
				continue
			}
			seenNode[nid] = true
			n := a.nodes[nid]
			if n == nil || n.decl == nil || n.fi == nil || n.isVar {
				continue
			}
			w := a.writes(written{n.decl, n.fi.aliases, n.pkg})
			for h := range w.vars {
				if !out[h] {
					out[h] = true
					queue = append(queue, h)
				}
			}
		}
	}
	return out
}

func (a *analysis) forwardWrites(changed map[string]bool) effects {
	var out effects
	seen := map[string]bool{}
	queue := slices.Collect(keys(changed))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		n := a.nodes[id]
		if n == nil {
			continue
		}
		if n.decl != nil && n.fi != nil {
			out.add(a.writes(written{n.decl, n.fi.aliases, n.pkg}))
		}
		queue = append(queue, n.deps...)
		for _, c := range n.icalls {
			queue = append(queue, a.byName[c.name]...)
		}
	}
	return out
}

func (a *analysis) linkedChange(cl, changed map[string]bool) bool {
	linked := false
	for q := range cl {
		for _, fi := range a.heads[q] {
			linked = linked || fi.linkname
		}
	}
	if !linked {
		return false
	}
	for id := range changed {
		if n := a.nodes[id]; n != nil && cl[n.pkg] {
			return true
		}
	}
	return false
}

func (u *node) calls(a *analysis, m *node) bool {
	for _, c := range u.icalls {
		if c.name == m.method && a.targets(c)[m.id] {
			return true
		}
	}
	return false
}

func (a *analysis) targets(c icall) map[string]bool {
	if m, ok := a.impl[c]; ok {
		return m
	}
	a.allTypes()
	m := map[string]bool{}
	a.impl[c] = m
	for _, nt := range a.types {
		if _, isIface := nt.Underlying().(*types.Interface); isIface {
			continue
		}
		var recv types.Type = nt
		if nt.TypeParams().Len() > 0 {
			for i := 0; i < nt.NumMethods(); i++ {
				if nt.Method(i).Name() == c.name {
					m[a.methodID(nt.Method(i))] = true
				}
			}
			continue
		}
		if !types.Implements(recv, c.iface) {
			recv = types.NewPointer(nt)
		}
		if obj, _, _ := types.LookupFieldOrMethod(recv, true, nt.Obj().Pkg(), c.name); obj != nil {
			if fn, ok := obj.(*types.Func); ok {
				m[a.methodID(fn)] = true
			}
		}
	}
	return m
}

func (a *analysis) allTypes() {
	if a.types != nil {
		return
	}
	a.types = []*types.Named{}
	for _, p := range a.in.Pkgs {
		for _, path := range []string{p.Path, p.Path + "_test"} {
			tp := a.done[path]
			if tp == nil {
				continue
			}
			for _, nm := range tp.Scope().Names() {
				if tn, ok := tp.Scope().Lookup(nm).(*types.TypeName); ok && !tn.IsAlias() {
					if nt, ok := tn.Type().(*types.Named); ok {
						a.types = append(a.types, nt)
					}
				}
			}
		}
	}
}

func (a *analysis) methodID(fn *types.Func) string {
	fn = fn.Origin()
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return ""
	}
	nt := named(sig.Recv().Type())
	if nt == nil || fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path() + "|" + nt.Obj().Name() + "." + fn.Name()
}

func keys(m map[string]bool) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func (a *analysis) wholeWhy(p string, cl map[string]bool, wild map[string]string, changed map[string]bool, writes effects, hasReach func(string) bool, reachPkg map[string]bool) string {
	for w, r := range wild {
		if cl[w] {
			return r + " in " + w
		}
	}
	if why := a.self[p]; why != "" {
		return why
	}
	if f, ok := a.flagged[p]; ok && reachPkg[p] {
		return f
	}
	if a.linkedChange(cl, changed) {
		return "a package linked by go:linkname and a changed declaration share the binary"
	}
	if writes.process && slices.ContainsFunc(a.tests[p], hasReach) {
		return "the change may write package or process state that another test reads"
	}
	return ""
}
