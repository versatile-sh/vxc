package probe

import (
	"context"
	"fmt"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/port"
)

// Finding is one analyzer diagnostic with a resolved position.
type Finding struct {
	Pos      token.Position
	Analyzer string
	Message  string
}

// String formats a finding as file:line:col: message.
func (f Finding) String() string {
	return fmt.Sprintf("%s:%d:%d: %s", f.Pos.Filename, f.Pos.Line, f.Pos.Column, f.Message)
}

// Analyzed is the outcome of one analysis run: the load numbers, the findings and what the driver had to skip.
type Analyzed struct {
	Typed
	Findings []Finding
	Skipped  int
	Panics   int
	Panic    string
	Facts    int
}

type objKey struct {
	a *analysis.Analyzer
	o types.Object
	t reflect.Type
}

type pkgKey struct {
	a *analysis.Analyzer
	p *types.Package
	t reflect.Type
}

type factStore struct {
	mu  sync.Mutex
	obj map[objKey]analysis.Fact
	pkg map[pkgKey]analysis.Fact
}

func copyFact(dst, src analysis.Fact) {
	reflect.ValueOf(dst).Elem().Set(reflect.ValueOf(src).Elem())
}

func closure(as []*analysis.Analyzer, keep func(*analysis.Analyzer) bool) []*analysis.Analyzer {
	var out []*analysis.Analyzer
	seen := map[*analysis.Analyzer]bool{}
	var add func(*analysis.Analyzer)
	add = func(a *analysis.Analyzer) {
		if seen[a] {
			return
		}
		seen[a] = true
		for _, r := range a.Requires {
			add(r)
		}
		out = append(out, a)
	}
	for _, a := range as {
		if keep(a) {
			add(a)
		}
	}
	return out
}

type driver struct {
	all, factOnly []*analysis.Analyzer
	facts         *factStore
	mu            sync.Mutex
	findings      []Finding
	skipped       atomic.Int64
	panics        atomic.Int64
	panicMsg      atomic.Value
	dir           string
}

// Analyze runs go/analysis analyzers over a typed load with an in-memory fact store.
// Analyzers with facts also run on dependencies; the others only on root packages.
func Analyze(ctx context.Context, now port.Clock, dir, pattern string, o TypedOptions, as []*analysis.Analyzer) (Analyzed, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Analyzed{}, err
	}
	d := &driver{
		all:      closure(as, func(*analysis.Analyzer) bool { return true }),
		factOnly: closure(as, func(a *analysis.Analyzer) bool { return len(a.FactTypes) > 0 }),
		facts:    &factStore{obj: map[objKey]analysis.Fact{}, pkg: map[pkgKey]analysis.Fact{}},
		dir:      abs,
	}
	if o.SkipDepFacts {
		d.factOnly = nil
	}
	o.DepInfo = len(d.factOnly) > 0
	o.AfterCheck = d.run
	t, err := TypeCheck(ctx, now, dir, pattern, o)
	if err != nil {
		return Analyzed{}, err
	}
	slices.SortFunc(d.findings, func(a, b Finding) int {
		if c := strings.Compare(a.Pos.Filename, b.Pos.Filename); c != 0 {
			return c
		}
		if a.Pos.Line != b.Pos.Line {
			return a.Pos.Line - b.Pos.Line
		}
		if a.Pos.Column != b.Pos.Column {
			return a.Pos.Column - b.Pos.Column
		}
		return strings.Compare(a.Message, b.Message)
	})
	d.findings = slices.Compact(d.findings)
	return Analyzed{Typed: t, Findings: d.findings, Skipped: int(d.skipped.Load()), Panics: int(d.panics.Load()), Panic: fmt.Sprint(d.panicMsg.Load()), Facts: len(d.facts.obj) + len(d.facts.pkg)}, nil
}

func (d *driver) run(p *Pkg) {
	if p.Info == nil || p.Types == nil {
		return
	}
	plan := d.factOnly
	if p.Root {
		plan = d.all
	}
	if len(plan) == 0 {
		return
	}
	results := map[*analysis.Analyzer]any{}
	for _, a := range plan {
		if len(p.Errors) > 0 && !a.RunDespiteErrors {
			d.skipped.Add(1)
			return
		}
		res, ok := d.runOne(p, a, results)
		if ok {
			results[a] = res
		}
	}
}

func (d *driver) runOne(p *Pkg, a *analysis.Analyzer, results map[*analysis.Analyzer]any) (res any, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			d.panics.Add(1)
			d.panicMsg.CompareAndSwap(nil, fmt.Sprintf("%s on %s: %v", a.Name, p.Listed.ImportPath, r))
			ok = false
		}
	}()
	of := map[*analysis.Analyzer]any{}
	for _, r := range a.Requires {
		v, have := results[r]
		if !have {
			return nil, false
		}
		of[r] = v
	}
	fset := p.Fset
	pass := &analysis.Pass{
		Analyzer:   a,
		Fset:       fset,
		Files:      p.Syntax,
		Pkg:        p.Types,
		TypesInfo:  p.Info,
		TypesSizes: types.SizesFor("gc", "amd64"),
		ResultOf:   of,
		ReadFile:   os.ReadFile,
		Report: func(diag analysis.Diagnostic) {
			if !p.Root {
				return
			}
			pos := fset.Position(diag.Pos)
			if rel, err := filepath.Rel(d.dir, pos.Filename); err == nil && !strings.HasPrefix(rel, "..") {
				pos.Filename = rel
			}
			d.mu.Lock()
			d.findings = append(d.findings, Finding{Pos: pos, Analyzer: a.Name, Message: diag.Message})
			d.mu.Unlock()
		},
	}
	d.bindFacts(pass, a)
	res, err := a.Run(pass)
	return res, err == nil
}

func (d *driver) bindFacts(pass *analysis.Pass, a *analysis.Analyzer) {
	s := d.facts
	pass.ImportObjectFact = func(obj types.Object, fact analysis.Fact) bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		f, ok := s.obj[objKey{a, obj, reflect.TypeOf(fact)}]
		if ok {
			copyFact(fact, f)
		}
		return ok
	}
	pass.ExportObjectFact = func(obj types.Object, fact analysis.Fact) {
		s.mu.Lock()
		s.obj[objKey{a, obj, reflect.TypeOf(fact)}] = fact
		s.mu.Unlock()
	}
	pass.ImportPackageFact = func(pkg *types.Package, fact analysis.Fact) bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		f, ok := s.pkg[pkgKey{a, pkg, reflect.TypeOf(fact)}]
		if ok {
			copyFact(fact, f)
		}
		return ok
	}
	pass.ExportPackageFact = func(fact analysis.Fact) {
		s.mu.Lock()
		s.pkg[pkgKey{a, pass.Pkg, reflect.TypeOf(fact)}] = fact
		s.mu.Unlock()
	}
	pass.AllObjectFacts = func() []analysis.ObjectFact {
		s.mu.Lock()
		defer s.mu.Unlock()
		var out []analysis.ObjectFact
		for k, f := range s.obj {
			if k.a == a {
				out = append(out, analysis.ObjectFact{Object: k.o, Fact: f})
			}
		}
		return out
	}
	pass.AllPackageFacts = func() []analysis.PackageFact {
		s.mu.Lock()
		defer s.mu.Unlock()
		var out []analysis.PackageFact
		for k, f := range s.pkg {
			if k.a == a {
				out = append(out, analysis.PackageFact{Package: k.p, Fact: f})
			}
		}
		return out
	}
}
