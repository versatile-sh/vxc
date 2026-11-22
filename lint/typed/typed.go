// Package typed is the Tier T engine: go/analysis analyzers over packages type-checked one at a time against the export
// data of their dependencies, with every result kept in a content-addressed cache.
package typed

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/port"
)

// Levers turns each optimisation on; vxlint enables all of them, the benchmarks switch one off at a time.
type Levers struct {
	SignatureOnlyDeps bool
	Cutoff            bool
	Prefilter         bool
	CriticalPath      bool
	ScopedFacts       bool
}

// AllLevers returns every lever on.
func AllLevers() Levers {
	return Levers{SignatureOnlyDeps: true, Cutoff: true, Prefilter: true, CriticalPath: true, ScopedFacts: true}
}

// Options configures one run. A nil Store runs without a cache; Version salts every key, so a new build never reads
// entries an older one wrote.
type Options struct {
	Dir       string
	Patterns  []string
	Analyzers []Analyzer
	Loader    Loader
	Store     cache.Store
	Workers   int
	Version   string
	Levers    Levers
}

// Stats counts what a run did: packages in the graph, how many were analysed for findings, type-checked, served by
// the cache, and how many roots the pre-filter reduced to a signature or facts check.
type Stats struct {
	Packages  int
	Roots     int
	Checked   int
	Hits      int
	Prefilter int
	DepErrors int
}

// Result is the outcome of a run: findings sorted and deduplicated, errors that make the verdict unusable, and stats.
type Result struct {
	Findings []port.Finding
	Checked  []string
	Errors   []error
	CacheErr error
	Stats    Stats
}

// Run loads the packages of opts.Patterns, checks each along the import graph and returns the findings of the roots.
func Run(ctx context.Context, opts Options) (Result, error) {
	if len(opts.Analyzers) == 0 {
		return Result{}, errors.New("no typed analyzer selected")
	}
	env, pkgs, err := opts.Loader.Load(ctx, opts.Dir, opts.Patterns)
	if err != nil {
		return Result{}, err
	}
	g, errs := newGraph(env, pkgs, opts)
	if len(errs) > 0 {
		return Result{Errors: errs}, nil
	}
	if g.roots == 0 {
		return Result{}, fmt.Errorf("no Go package matches %s in %s", strings.Join(opts.Patterns, " "), opts.Dir)
	}
	workers := opts.Workers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	g.schedule(ctx, workers)
	return g.result(), ctx.Err()
}

type mode uint8

const (
	modeSig mode = iota
	modeFacts
	modeFull
)

func (m mode) String() string { return [...]string{"sig", "facts", "full"}[m] }

type graph struct {
	env    Env
	opts   Options
	nodes  []*node
	byID   map[string]*node
	facts  []*analysis.Analyzer
	roots  int
	mu     sync.Mutex
	errs   []error
	stats  Stats
	report map[*analysis.Analyzer]string

	cacheErr atomic.Pointer[error]
}

func newGraph(env Env, pkgs []*Package, opts Options) (*graph, []error) {
	g := &graph{env: env, opts: opts, byID: map[string]*node{}, report: map[*analysis.Analyzer]string{}}
	var enabled []*analysis.Analyzer
	for _, a := range opts.Analyzers {
		enabled = append(enabled, a.Analyzer)
		g.report[a.Analyzer] = a.Name
	}
	if opts.Levers.ScopedFacts {
		g.facts = factAnalyzers(enabled)
	} else {
		var all []*analysis.Analyzer
		for _, n := range Names() {
			all = append(all, Registry[n].Analyzer)
		}
		g.facts = factAnalyzers(all)
	}
	var errs []error
	tested := map[string]bool{}
	for _, p := range pkgs {
		if p.ForTest != "" && p.Path() == p.ForTest && !p.DepOnly {
			tested[p.ForTest] = true
		}
	}
	for _, p := range pkgs {
		if p.Name == "main" && strings.HasSuffix(p.ID, ".test") || p.ID == "unsafe" {
			continue
		}
		if p.Error != nil {
			errs = append(errs, fmt.Errorf("%s: %s", p.ID, strings.TrimSpace(p.Error.Err)))
			continue
		}
		n := &node{pkg: p, g: g, mode: modeSig}
		if len(g.facts) > 0 {
			n.mode = modeFacts
		}
		if !p.DepOnly && !tested[p.ID] {
			n.root = true
			g.roots++
		}
		g.byID[p.ID] = n
		g.nodes = append(g.nodes, n)
	}
	if len(errs) > 0 {
		slices.SortFunc(errs, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
		return nil, errs
	}
	for _, n := range g.nodes {
		for _, id := range n.pkg.Imports {
			if d := g.byID[id]; d != nil {
				n.deps = append(n.deps, d)
				d.dependents = append(d.dependents, n)
			}
		}
		slices.SortFunc(n.deps, func(a, b *node) int { return strings.Compare(a.pkg.ID, b.pkg.ID) })
		n.pending.Store(int32(len(n.deps)))
		n.users.Store(int32(len(n.dependents)))
	}
	for _, n := range g.nodes {
		if n.root {
			g.plan(n)
		} else {
			n.run = g.facts
		}
	}
	if !acyclic(g.nodes) {
		return nil, []error{errors.New("import cycle in the package graph")}
	}
	g.stats.Packages, g.stats.Roots = len(g.nodes), g.roots
	return g, nil
}

func (g *graph) plan(n *node) {
	imports := map[string]bool{}
	for _, d := range n.deps {
		imports[d.pkg.Path()] = true
	}
	var reporters []*analysis.Analyzer
	for _, a := range g.opts.Analyzers {
		if !g.opts.Levers.Prefilter || a.Imports == nil || slices.ContainsFunc(a.Imports, func(p string) bool { return imports[p] }) {
			reporters = append(reporters, a.Analyzer)
		}
	}
	if len(reporters) == 0 {
		g.stats.Prefilter++
		n.run = g.facts
		return
	}
	n.mode = modeFull
	n.reports = map[*analysis.Analyzer]bool{}
	for _, a := range reporters {
		n.reports[a] = true
	}
	n.run = closure(append(append([]*analysis.Analyzer{}, reporters...), g.facts...))
}

func acyclic(nodes []*node) bool {
	left := make(map[*node]int, len(nodes))
	var queue []*node
	for _, n := range nodes {
		left[n] = len(n.deps)
		if left[n] == 0 {
			queue = append(queue, n)
		}
	}
	seen := 0
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		seen++
		for _, d := range n.dependents {
			if left[d]--; left[d] == 0 {
				queue = append(queue, d)
			}
		}
	}
	return seen == len(nodes)
}

func (g *graph) fail(err error) {
	g.mu.Lock()
	g.errs = append(g.errs, err)
	g.mu.Unlock()
}

func (g *graph) result() Result {
	seen := map[port.Finding]bool{}
	var out []port.Finding
	for _, n := range g.nodes {
		if n.mode != modeFull {
			continue
		}
		for _, f := range n.findings {
			k := f.finding()
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	port.SortFindings(out)
	slices.SortFunc(g.errs, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
	var checked []string
	for _, n := range g.nodes {
		if n.hit {
			g.stats.Hits++
		} else if n.checked {
			g.stats.Checked++
			checked = append(checked, n.pkg.ID)
		}
		if n.depErrors {
			g.stats.DepErrors++
		}
	}
	slices.Sort(checked)
	r := Result{Findings: out, Checked: checked, Errors: g.errs, Stats: g.stats}
	if e := g.cacheErr.Load(); e != nil {
		r.CacheErr = *e
	}
	return r
}
