package typed

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/gcexportdata"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/port"
)

const schema = "vxlint-typed-3"

type node struct {
	g          *graph
	pkg        *Package
	root       bool
	mode       mode
	run        []*analysis.Analyzer
	reports    map[*analysis.Analyzer]bool
	runKey     string
	deps       []*node
	dependents []*node
	pending    atomic.Int64
	users      atomic.Int64
	prio, seq  int

	key       cache.Key
	out       cache.Key
	export    []byte
	records   factSet
	findings  []finding
	hit       bool
	checked   bool
	depErrors bool
	failed    bool

	factsOnce  sync.Once
	factsMap   map[factKey]analysis.Fact
	resolved   sync.Map
	exportOnce sync.Once
	hasFacts   bool
	types      *types.Package
	deep       cache.Key
}

const typecheckRule = "typecheck"

type finding struct {
	File               string
	Line, Col, Offset  int
	Rule, Message, Pkg string
}

func (f finding) finding() port.Finding {
	return port.Finding{Pos: token.Position{Filename: f.File, Line: f.Line, Column: f.Col, Offset: f.Offset}, Rule: f.Rule, Message: f.Message}
}

func write(b *bytes.Buffer, parts ...string) {
	for _, p := range parts {
		var n [binary.MaxVarintLen64]byte
		b.Write(n[:binary.PutUvarint(n[:], uint64(len(p)))])
		b.WriteString(p)
	}
}

func (n *node) files() []string {
	if len(n.pkg.Compiled) > 0 {
		return n.pkg.Compiled
	}
	out := make([]string, 0, len(n.pkg.GoFiles)+len(n.pkg.CgoFiles))
	for _, f := range n.pkg.GoFiles {
		out = append(out, filepath.Join(n.pkg.Dir, f))
	}
	for _, f := range n.pkg.CgoFiles {
		out = append(out, filepath.Join(n.pkg.Dir, f))
	}
	return out
}

func (n *node) sourcePath(name string) string {
	if len(n.pkg.CgoFiles) == 0 || filepath.Dir(name) == n.pkg.Dir {
		return name
	}
	if base := filepath.Base(name); slices.Contains(n.pkg.CgoFiles, base) {
		return filepath.Join(n.pkg.Dir, base)
	}
	return name
}

func (n *node) immutable() bool {
	if n.pkg.Standard {
		return true
	}
	mc := n.g.env.ModCache
	return mc != "" && strings.HasPrefix(n.pkg.Dir, mc+string(filepath.Separator)) && n.pkg.Module != nil && n.pkg.Module.Version != ""
}

func (n *node) bodies() bool {
	return n.mode != modeSig || !n.g.opts.Levers.SignatureOnlyDeps
}

func (n *node) computeKey(srcs [][]byte) cache.Key {
	g := n.g
	var b bytes.Buffer
	e := g.env
	write(&b, schema, g.opts.Version, g.opts.Settings, e.GoVersion, e.GOOS, e.GOARCH, e.CgoEnabled, e.GoFlags, e.Experiment, e.GOROOT, strings.Join(e.Tags, ","))
	write(&b, n.mode.String(), fmt.Sprint(n.bodies()), n.pkg.ID, n.pkg.Name, n.pkg.Dir, n.goVersion())
	b.WriteString(n.runKey)
	files := n.files()
	if n.immutable() {
		if m := n.pkg.Module; m != nil {
			write(&b, m.Path, m.Version)
		}
		write(&b, files...)
	} else {
		for i, f := range files {
			var sum cache.Key
			if len(n.pkg.Sums) == len(files) {
				sum = n.pkg.Sums[i]
			} else {
				sum = sha256.Sum256(srcs[i])
			}
			write(&b, f, string(sum[:]))
		}
	}
	for _, d := range n.deps {
		k := d.key
		if g.opts.Levers.Cutoff {
			k = d.out
		}
		write(&b, d.pkg.ID, string(k[:]))
	}
	return sha256.Sum256(b.Bytes())
}

func (n *node) goVersion() string {
	m := n.pkg.Module
	switch {
	case m == nil:
		return ""
	case m.GoVersion == "":
		return missingDirectiveVersion
	}
	return "go" + m.GoVersion
}

var syntaxOnly = map[string]bool{"ineffassign": true, "misspell": true}

const missingDirectiveVersion = "go1.16"

var (
	nodeHit    = debug.NewCounter("typed.node.hit")
	nodeCheck  = debug.NewSpan("typed.node.check")
	nodeDecode = debug.NewSpan("typed.decode")
)

func (n *node) process() {
	for _, d := range n.deps {
		if d.failed {
			n.failed = true
			return
		}
	}
	srcs, err := n.read()
	if err != nil {
		n.failed = true
		n.g.fail(n.pkg.ID, err)
		return
	}
	n.key = n.computeKey(srcs)
	n.reuse()
	if n.load() {
		nodeHit.Add(1)
		return
	}
	w := n.weight()
	n.g.budget.acquire(w)
	end := nodeCheck.Start()
	err = n.check(srcs)
	end()
	n.g.budget.release(w)
	if err != nil {
		n.failed = true
		n.g.fail(n.pkg.ID, err)
		return
	}
	n.checked = true
	n.save()
}

func (n *node) weight() int64 {
	var w int64
	for _, f := range n.files() {
		if fi, err := os.Stat(f); err == nil {
			w += fi.Size()
		}
	}
	if n.mode == modeSig {
		w /= 4
	}
	return w
}

func (n *node) read() ([][]byte, error) {
	files := n.files()
	srcs := make([][]byte, len(files))
	if n.g.opts.Store != nil && (n.immutable() || len(n.pkg.Sums) == len(files)) {
		return srcs, nil
	}
	for i, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		srcs[i] = b
	}
	return srcs, nil
}

func (n *node) check(srcs [][]byte) error {
	files := n.files()
	fset := token.NewFileSet()
	if n.g.opts.Levers.SharedImports {
		fset = n.g.fset
	}
	pmode := parser.AllErrors | parser.ParseComments
	if n.mode == modeSig {
		pmode = parser.SkipObjectResolution
	}
	var syntax []*ast.File
	var typeErrs []error
	for i, name := range files {
		src := srcs[i]
		if src == nil {
			b, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			src = b
		}
		f, err := parser.ParseFile(fset, name, src, pmode)
		if err != nil {
			typeErrs = append(typeErrs, err)
		}
		if f != nil {
			syntax = append(syntax, f)
		}
	}
	imp := &importer{n: n, fset: fset, imports: map[string]*types.Package{}}
	conf := types.Config{
		Importer:         imp,
		IgnoreFuncBodies: !n.bodies(),
		FakeImportC:      len(n.pkg.Compiled) == 0,
		Sizes:            types.SizesFor("gc", n.g.env.GOARCH),
		GoVersion:        n.goVersion(),
		Error:            func(err error) { typeErrs = append(typeErrs, err) },
	}
	var info *types.Info
	if n.mode != modeSig {
		info = sizedInfo(fset, syntax)
	}
	pkg, _ := conf.Check(n.pkg.Path(), fset, syntax, info)
	if len(typeErrs) > 0 {
		n.depErrors = true
		if n.mode == modeFull {
			n.findings = append(n.findings, n.typecheckFindings(fset, typeErrs)...)
		}
	}
	if n.mode == modeFull || (n.mode != modeSig && len(typeErrs) == 0) {
		if err := n.analyze(fset, syntax, pkg, info, imp.imports, len(typeErrs) > 0); err != nil && (n.mode == modeFull || len(n.pkg.CgoFiles) == 0) {
			return err
		} else if err != nil {
			n.depErrors = true
		}
	}
	var buf bytes.Buffer
	if err := gcexportdata.Write(&buf, fset, pkg); err != nil {
		return fmt.Errorf("%s: export data: %w", n.pkg.ID, err)
	}
	n.export = buf.Bytes()
	n.out = n.outHash(pkg)
	return nil
}

func (n *node) typecheckFindings(fset *token.FileSet, errs []error) []finding {
	var out []finding
	add := func(p token.Position, msg string) {
		out = append(out, finding{File: n.sourcePath(p.Filename), Line: p.Line, Col: p.Column, Offset: p.Offset, Rule: typecheckRule, Message: msg})
	}
	for _, err := range errs {
		var list scanner.ErrorList
		var te types.Error
		switch {
		case errors.As(err, &list):
			for _, e := range list {
				add(e.Pos, e.Msg)
			}
		case errors.As(err, &te):
			add(fset.Position(te.Pos), te.Msg)
		default:
			add(token.Position{}, err.Error())
		}
	}
	return out
}

func (n *node) outHash(pkg *types.Package) cache.Key {
	if !n.g.opts.Levers.Cutoff {
		return n.key
	}
	var b bytes.Buffer
	b.WriteString(fingerprint(pkg))
	for _, h := range n.records.Heads {
		write(&b, h.Analyzer, h.Obj, h.Type)
	}
	write(&b, string(n.records.Stream))
	for _, d := range n.deps {
		write(&b, d.pkg.ID, string(d.out[:]))
	}
	return sha256.Sum256(b.Bytes())
}

type importer struct {
	n       *node
	fset    *token.FileSet
	imports map[string]*types.Package
}

func (i *importer) Import(path string) (*types.Package, error) { return i.ImportFrom(path, "", 0) }

func (i *importer) ImportFrom(path, _ string, _ types.ImportMode) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	id := path
	if m, ok := i.n.pkg.ImportMap[path]; ok {
		id = m
	}
	if p := i.imports[path]; p != nil && p.Complete() {
		return p, nil
	}
	d := i.n.g.byID[id]
	if d == nil {
		return nil, fmt.Errorf("package %q has no export data", id)
	}
	if i.n.g.opts.Levers.SharedImports {
		p, err := d.decoded()
		if err == nil {
			i.imports[path] = p
		}
		return p, err
	}
	data := d.exportData()
	if data == nil {
		return nil, fmt.Errorf("package %q has no export data", id)
	}
	return gcexportdata.Read(bytes.NewReader(data), i.fset, i.imports, d.pkg.Path())
}

func (n *node) decoded() (*types.Package, error) {
	n.g.decode.Lock()
	defer n.g.decode.Unlock()
	return n.decode()
}

func (n *node) decode() (*types.Package, error) {
	defer nodeDecode.Start()()
	if n.types.Complete() {
		return n.types, nil
	}
	view := map[string]*types.Package{"unsafe": types.Unsafe}
	var walk func(*node) error
	walk = func(d *node) error {
		for _, x := range d.deps {
			if _, ok := view[x.pkg.Path()]; ok {
				continue
			}
			view[x.pkg.Path()] = x.types
			if _, err := x.decode(); err != nil {
				return err
			}
			if err := walk(x); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(n); err != nil {
		return nil, err
	}
	data := n.exportData()
	if data == nil {
		return nil, fmt.Errorf("package %q has no export data", n.pkg.ID)
	}
	view[n.pkg.Path()] = n.types
	p, err := gcexportdata.Read(bytes.NewReader(data), n.g.fset, view, n.pkg.Path())
	if err == nil {
		n.export = nil
	}
	return p, err
}

func (n *node) analyze(fset *token.FileSet, syntax []*ast.File, pkg *types.Package, info *types.Info, imports map[string]*types.Package, illTyped bool) error {
	facts := newFactStore(n, imports)
	results := map[*analysis.Analyzer]any{}
	var module *analysis.Module
	if m := n.pkg.Module; m != nil {
		module = &analysis.Module{Path: m.Path, Version: m.Version, GoVersion: m.GoVersion}
	}
	for _, a := range n.run {
		if illTyped && !syntaxOnly[a.Name] {
			continue
		}
		of := map[*analysis.Analyzer]any{}
		for _, r := range a.Requires {
			of[r] = results[r]
		}
		pass := &analysis.Pass{
			Analyzer:   a,
			Fset:       fset,
			Files:      syntax,
			Pkg:        pkg,
			TypesInfo:  info,
			TypesSizes: types.SizesFor("gc", n.g.env.GOARCH),
			ResultOf:   of,
			ReadFile:   os.ReadFile,
			Module:     module,
			Report: func(d analysis.Diagnostic) {
				if !n.reports[a] {
					return
				}
				p := fset.Position(d.Pos)
				n.findings = append(n.findings, finding{File: n.sourcePath(p.Filename), Line: p.Line, Col: p.Column, Offset: p.Offset, Rule: n.g.report[a], Message: d.Message})
			},
		}
		facts.bind(pass, a)
		res, err := runPass(a, pass)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", n.pkg.ID, a.Name, err)
		}
		results[a] = res
	}
	recs, err := facts.encode()
	if err != nil {
		return fmt.Errorf("%s: facts: %w", n.pkg.ID, err)
	}
	n.records = recs
	return nil
}

func runPass(a *analysis.Analyzer, pass *analysis.Pass) (res any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return a.Run(pass)
}

func sizedInfo(fset *token.FileSet, files []*ast.File) *types.Info {
	size := 0
	for _, f := range files {
		size += fset.File(f.FileStart).Size()
	}
	return &types.Info{
		Types:        make(map[ast.Expr]types.TypeAndValue, size/36),
		Defs:         make(map[*ast.Ident]types.Object, size/200),
		Uses:         make(map[*ast.Ident]types.Object, size/52),
		Implicits:    make(map[ast.Node]types.Object),
		Instances:    make(map[*ast.Ident]types.Instance),
		Selections:   make(map[*ast.SelectorExpr]*types.Selection, size/1000),
		Scopes:       make(map[ast.Node]*types.Scope, size/140),
		FileVersions: make(map[*ast.File]string, len(files)),
	}
}
