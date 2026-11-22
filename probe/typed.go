package probe

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/versatile-sh/go-versatile/port"
)

// Pkg is one package of the dependency graph while it is being type-checked.
type Pkg struct {
	Listed *Listed
	Root   bool
	Types  *types.Package
	Info   *types.Info
	Syntax []*ast.File
	Fset   *token.FileSet
	Errors []types.Error

	deps       []*Pkg
	dependents []*Pkg
	pending    atomic.Int32
}

// TypedOptions selects what a typed load checks: test variants, dependency bodies, workers and a per-package hook.
type TypedOptions struct {
	Test         bool
	DepBodies    bool
	DepInfo      bool
	SkipDepFacts bool
	Workers      int
	AfterCheck   func(*Pkg)
}

// Typed is the outcome of one typed load.
type Typed struct {
	List        time.Duration
	Check       time.Duration
	ParseCPU    time.Duration
	CheckCPU    time.Duration
	Packages    int
	Roots       int
	Files       int
	RootErrors  int
	DepErrors   int
	SampleError string
	PeakRSSKiB  int64
}

type graph struct {
	byID map[string]*Pkg
}

type importer struct {
	g *graph
	p *Pkg
}

func (i importer) Import(path string) (*types.Package, error) { return i.ImportFrom(path, "", 0) }

func (i importer) ImportFrom(path, _ string, _ types.ImportMode) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	id := path
	if m, ok := i.p.Listed.ImportMap[path]; ok {
		id = m
	}
	q := i.g.byID[id]
	if q == nil || q.Types == nil {
		return nil, fmt.Errorf("package %q is not loaded", id)
	}
	return q.Types, nil
}

// PeakRSSKiB returns the peak resident set size of this process in KiB.
func PeakRSSKiB() int64 {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return ru.Maxrss
}

// TypeCheck lists the packages of pattern with go list, then type-checks them from source in parallel along the import graph.
func TypeCheck(now port.Clock, dir, pattern string, o TypedOptions) (Typed, error) {
	l, err := GoList(now, dir, pattern, ListOptions{Test: o.Test, LoaderOnly: true})
	if err != nil {
		return Typed{}, err
	}
	g, pkgs, err := buildGraph(l.Packages)
	if err != nil {
		return Typed{}, err
	}
	out := Typed{List: l.Elapsed, Packages: len(pkgs)}
	if len(pkgs) == 0 {
		return out, nil
	}
	workers := o.Workers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	fset := token.NewFileSet()
	var parseNS, checkNS, files atomic.Int64
	start := now()
	ready := make(chan *Pkg, len(pkgs))
	var remaining atomic.Int64
	remaining.Store(int64(len(pkgs)))
	for _, p := range pkgs {
		if p.pending.Load() == 0 {
			ready <- p
		}
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range ready {
				checkOne(now, g, fset, p, o, &parseNS, &checkNS, &files)
				if o.AfterCheck != nil {
					o.AfterCheck(p)
				}
				p.Syntax, p.Info = nil, nil
				for _, d := range p.dependents {
					if d.pending.Add(-1) == 0 {
						ready <- d
					}
				}
				if remaining.Add(-1) == 0 {
					close(ready)
				}
			}
		}()
	}
	wg.Wait()
	out.Check = now().Sub(start)
	out.ParseCPU, out.CheckCPU, out.Files = time.Duration(parseNS.Load()), time.Duration(checkNS.Load()), int(files.Load())
	for _, p := range pkgs {
		if p.Root {
			out.Roots++
			out.RootErrors += len(p.Errors)
		} else {
			out.DepErrors += len(p.Errors)
		}
		if out.SampleError == "" && len(p.Errors) > 0 {
			out.SampleError = p.Errors[0].Error()
		}
	}
	out.PeakRSSKiB = PeakRSSKiB()
	return out, nil
}

func buildGraph(listed []*Listed) (*graph, []*Pkg, error) {
	roots := map[string]bool{}
	for _, l := range listed {
		if !l.DepOnly {
			roots[l.ImportPath] = true
		}
	}
	g := &graph{byID: map[string]*Pkg{}}
	var pkgs []*Pkg
	for _, l := range listed {
		if l.Name == "main" && strings.HasSuffix(l.ImportPath, ".test") {
			continue
		}
		p := &Pkg{Listed: l, Root: !l.DepOnly}
		g.byID[l.ImportPath] = p
		pkgs = append(pkgs, p)
	}
	for _, p := range pkgs {
		l := p.Listed
		if p.Root && l.ForTest != "" && l.ForTest == strings.TrimSuffix(l.ImportPath, " ["+l.ForTest+".test]") && roots[l.ForTest] {
			g.byID[l.ForTest].Root = false
		}
	}
	for _, p := range pkgs {
		for _, id := range p.Listed.Imports {
			if d := g.byID[id]; d != nil {
				p.deps = append(p.deps, d)
				d.dependents = append(d.dependents, p)
			}
		}
		p.pending.Store(int32(len(p.deps))) //nolint:gosec // a package imports far fewer than 2^31 packages
	}
	if !acyclic(pkgs) {
		return nil, nil, errors.New("import cycle in the package graph")
	}
	return g, pkgs, nil
}

func acyclic(pkgs []*Pkg) bool {
	left := make(map[*Pkg]int, len(pkgs))
	var queue []*Pkg
	for _, p := range pkgs {
		left[p] = len(p.deps)
		if left[p] == 0 {
			queue = append(queue, p)
		}
	}
	seen := 0
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		seen++
		for _, d := range p.dependents {
			if left[d]--; left[d] == 0 {
				queue = append(queue, d)
			}
		}
	}
	return seen == len(pkgs)
}

func checkOne(now port.Clock, g *graph, fset *token.FileSet, p *Pkg, o TypedOptions, parseNS, checkNS, files *atomic.Int64) {
	l := p.Listed
	p.Fset = fset
	if l.ImportPath == "unsafe" {
		p.Types = types.Unsafe
		return
	}
	mode := parser.SkipObjectResolution
	if p.Root {
		mode |= parser.ParseComments
	}
	t0 := now()
	for _, name := range append(append([]string{}, l.GoFiles...), l.CgoFiles...) {
		f, err := parser.ParseFile(fset, l.Dir+"/"+name, nil, mode)
		if f != nil {
			p.Syntax = append(p.Syntax, f)
		}
		if err != nil {
			p.Errors = append(p.Errors, types.Error{Fset: fset, Msg: err.Error()})
		}
	}
	files.Add(int64(len(p.Syntax)))
	t1 := now()
	parseNS.Add(int64(t1.Sub(t0)))
	bodies := p.Root || o.DepBodies
	conf := types.Config{
		Importer:         importer{g: g, p: p},
		IgnoreFuncBodies: !bodies,
		FakeImportC:      true,
		Sizes:            types.SizesFor("gc", runtime.GOARCH),
		Error: func(err error) {
			var te types.Error
			if errors.As(err, &te) {
				p.Errors = append(p.Errors, te)
			}
		},
	}
	if l.Module != nil && l.Module.GoVersion != "" {
		conf.GoVersion = "go" + l.Module.GoVersion
	}
	if bodies || o.DepInfo {
		p.Info = &types.Info{
			Types:        map[ast.Expr]types.TypeAndValue{},
			Defs:         map[*ast.Ident]types.Object{},
			Uses:         map[*ast.Ident]types.Object{},
			Implicits:    map[ast.Node]types.Object{},
			Instances:    map[*ast.Ident]types.Instance{},
			Selections:   map[*ast.SelectorExpr]*types.Selection{},
			Scopes:       map[ast.Node]*types.Scope{},
			FileVersions: map[*ast.File]string{},
		}
	}
	p.Types, _ = conf.Check(l.ImportPath, fset, p.Syntax, p.Info)
	checkNS.Add(int64(now().Sub(t1)))
}
