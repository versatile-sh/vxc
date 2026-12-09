package app

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/vet"
	"github.com/versatile-sh/vxc/lint/typedapi"
	"github.com/versatile-sh/vxc/test/trace"
)

var vetSuite = []string{
	"appends", "asmdecl", "assign", "atomic", "bools", "buildtag", "cgocall", "composites", "copylocks", "defers",
	"directive", "errorsas", "framepointer", "httpresponse", "hostport", "ifaceassert", "loopclosure", "lostcancel",
	"nilfunc", "printf", "shift", "sigchanyzer", "slog", "stdmethods", "stdversion", "stringintconv", "structtag",
	"tests", "testinggoroutine", "timeformat", "unmarshal", "unreachable", "unsafeptr", "unusedresult", "waitgroup",
}

var vetAliases = map[string]string{"bool": "bools", "buildtags": "buildtag", "methods": "stdmethods", "rangeloops": "loopclosure"}

var vetFlagNames = []string{
	"appends", "asmdecl", "assign", "atomic", "bool", "bools", "buildtag", "buildtags", "cgocall", "composites",
	"copylocks", "defers", "directive", "errorsas", "framepointer", "hostport", "httpresponse",
	"ifaceassert", "loopclosure", "lostcancel", "methods", "nilfunc", "printf", "rangeloops", "shift", "sigchanyzer",
	"slog", "stdmethods", "stdversion", "stringintconv", "structtag", "testinggoroutine", "tests", "timeformat",
	"unmarshal", "unreachable", "unsafeptr", "unusedresult", "waitgroup",
}

func vetAnalyzers(value string) ([]string, error) {
	switch {
	case value == "":
		return goTestVet, nil
	case strings.Contains(value, "="):
		return nil, fmt.Errorf("-vet argument cannot contain equal signs")
	case strings.Contains(value, " "):
		return nil, fmt.Errorf("-vet argument is comma-separated list, cannot contain spaces")
	}
	var names []string
	single, off := "", false
	for arg := range strings.SplitSeq(value, ",") {
		switch {
		case arg == "":
			return nil, fmt.Errorf("-vet argument contains empty list element")
		case arg == "all" || arg == "off":
			single, off, names = arg, arg == "off", nil
		case !slices.Contains(vetFlagNames, arg):
			return nil, fmt.Errorf("-vet argument must be a supported analyzer or a distinguished value; found %s", arg)
		default:
			names = append(names, cmp.Or(vetAliases[arg], arg))
		}
	}
	switch {
	case len(names) > 1 && single != "":
		return nil, fmt.Errorf("-vet does not accept %q in a list with other analyzers", single)
	case off:
		return nil, nil
	case len(names) == 0:
		return vetSuite, nil
	}
	return slices.DeleteFunc(slices.Clone(vetSuite), func(n string) bool { return !slices.Contains(names, n) }), nil
}

func vetUsage(value string) string {
	if _, err := vetAnalyzers(value); err != nil {
		return fmt.Sprintf("invalid value %q for flag -vet: %v\nusage: go test [build/test flags] [packages] [build/test flags & test binary flags]\nRun 'go help test' and 'go help testflag' for details.\n", value, err)
	}
	return ""
}

type vetRun struct {
	jobs     map[string]*vetJob
	finished chan struct{}
	warned   sync.Once
	viaGo    sync.Map
	stderr   io.Writer
	mu       sync.Mutex
}

type vetJob struct {
	pkg      *load.Package
	done     chan struct{}
	pending  int
	failed   bool
	closed   bool
	findings []port.Finding
	blocks   []failBlock
	warn     string
}

type vetSink struct {
	mu    sync.Mutex
	jobs  map[string]*vetJob
	names []string
	cwd   string
	local bool
	shift *coverShift
}

func nativeVet(ctx context.Context, dir string, o options, rf goFlags, ldflags []string, pkgs []*load.Package, cached []bool, tools coverTools, stderr io.Writer) *vetRun {
	in, ok := nativeInstrument(rf, ldflags)
	if o.build != "native" || !ok {
		return nil
	}
	names, err := vetAnalyzers(rf.vet)
	if err != nil || len(names) == 0 {
		return nil
	}
	v := &vetRun{jobs: map[string]*vetJob{}, finished: make(chan struct{}), stderr: stderr}
	var vetted []*load.Package
	for i, p := range pkgs {
		noTests := len(p.TestGoFiles)+len(p.XTestGoFiles) == 0
		if (!cached[i] || noTests) && p.Err == nil && len(p.GoFiles)+len(p.CgoFiles)+len(p.TestGoFiles)+len(p.XTestGoFiles) > 0 {
			vetted = append(vetted, p)
			v.jobs[p.ImportPath] = &vetJob{pkg: p, done: make(chan struct{})}
		}
	}
	if len(vetted) == 0 {
		return nil
	}
	cwd := absDir(dir)
	sink := &vetSink{jobs: v.jobs, names: names, cwd: cwd, local: rf.cover && rf.coverpkg == ""}
	if in.Cover != nil {
		sink.shift = &coverShift{ctx: ctx, tools: tools, mode: in.Cover.Mode, on: func(p *load.Package) bool { return rf.coverpkg == "" || rf.coverSet.has(p.ImportPath) }}
	}
	go func() {
		defer close(v.finished)
		start := time.Now()
		findings, partial, err := runVet(ctx, cwd, o, in.Tags, in.Race, names, vetted, sink)
		o.tr.Add(trace.Vet, "", time.Since(start).Seconds(), 0, false)
		sink.settle(ctx, findings, partial, err)
	}()
	return v
}

func rootBase(id string) string {
	if i := strings.Index(id, " ["); i >= 0 {
		return strings.TrimSuffix(id[i+2:], ".test]")
	}
	return id
}

func (s *vetSink) Planned(ids []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		if j, ok := s.jobs[rootBase(id)]; ok {
			j.pending++
		}
	}
}

func (s *vetSink) Done(id string, findings []port.Finding, failed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[rootBase(id)]
	if !ok || j.closed {
		return
	}
	for _, f := range findings {
		if slices.Contains(s.names, f.Rule) {
			j.findings = append(j.findings, f)
		}
	}
	j.failed = j.failed || failed
	if j.pending--; j.pending == 0 && !j.failed {
		port.SortFindings(j.findings)
		j.blocks = failBlocks(j.pkg, s.shift.apply(j.pkg, j.findings), s.names, s.cwd, s.local)
		j.closed = true
		close(j.done)
	}
}

func (s *vetSink) settle(ctx context.Context, findings []port.Finding, partial, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	warn, partly := "", ""
	if err != nil && ctx.Err() == nil {
		warn = "vxtest: warning: vet: " + err.Error()
	}
	if partial != nil && ctx.Err() == nil {
		partly = "vxtest: warning: vet: " + partial.Error()
	}
	findings = slices.DeleteFunc(findings, func(f port.Finding) bool { return !slices.Contains(s.names, f.Rule) })
	for _, j := range s.jobs {
		if j.closed {
			continue
		}
		if err == nil {
			j.blocks = failBlocks(j.pkg, s.shift.apply(j.pkg, findings), s.names, s.cwd, s.local)
		}
		if j.warn = warn; j.warn == "" && j.failed && len(j.blocks) == 0 {
			j.warn = partly
		}
		j.closed = true
		close(j.done)
	}
}

func runVet(ctx context.Context, dir string, o options, tags []string, race bool, names []string, pkgs []*load.Package, roots typed.RootSink) (findings []port.Finding, partial, err error) {
	as, err := vet.Select(names)
	if err != nil {
		return nil, nil, err
	}
	if race {
		tags = append(slices.Clone(tags), "race")
	}
	loader := typed.KitLoad{Tags: tags, Environ: os.Environ()}
	opts := typed.Options{Dir: dir, Cwd: dir, Patterns: importPaths(pkgs), Analyzers: as, Workers: runtime.GOMAXPROCS(0), Version: typedapi.BuildVersion(), Levers: typed.AllLevers(), Roots: roots}
	if o.cache != "" {
		root := filepath.Join(o.cache, "vet")
		loader.CacheDir = filepath.Join(root, "load")
		opts.Store, opts.DepStore = cache.Dir(filepath.Join(root, "project")), cache.Dir(filepath.Join(root, "deps"))
	}
	opts.Loader = gatedLoad{KitLoad: loader, gate: o.exported}
	res, err := typed.Run(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	if len(res.Errors) == 0 {
		return res.Findings, nil, nil
	}
	if len(res.Findings) == 0 {
		return nil, nil, res.Errors[0]
	}
	return res.Findings, res.Errors[0], nil
}

func failBlocks(p *load.Package, findings []port.Finding, names []string, cwd string, localCover bool) []failBlock {
	rank := map[string]int{}
	for i, f := range slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles) {
		rank[filepath.Join(p.Dir, f)] = i + 1
	}
	xtest := len(p.GoFiles) + len(p.CgoFiles) + len(p.TestGoFiles)
	var variant, external []port.Finding
	seen := map[string]bool{}
	for _, f := range findings {
		k := fmt.Sprintf("%s:%d:%d:%s:%s", f.Pos.Filename, f.Pos.Line, f.Pos.Column, f.Rule, f.Message)
		r := rank[f.Pos.Filename]
		switch {
		case seen[k] || r == 0:
			continue
		case r > xtest:
			external = append(external, f)
		default:
			variant = append(variant, f)
		}
		seen[k] = true
	}
	var out []failBlock
	if len(variant) > 0 {
		head, desc := "# "+p.ImportPath+"\n", p.ImportPath
		if len(p.TestGoFiles) > 0 || len(p.XTestGoFiles) > 0 && (p.Name == "main" || localCover) {
			head, desc = "# "+p.ImportPath+"\n# ["+p.ImportPath+"]\n", p.ImportPath+" ["+p.ImportPath+".test]"
		}
		out = append(out, failBlock{desc: desc, text: head + vetLines(variant, names, rank, p.Dir, cwd)})
	}
	if len(external) > 0 {
		x := p.ImportPath + "_test"
		out = append(out, failBlock{desc: x + " [" + p.ImportPath + ".test]", text: "# " + x + "\n# [" + x + "]\n" + vetLines(external, names, rank, p.Dir, cwd)})
	}
	return out
}

func vetLines(findings []port.Finding, names []string, rank map[string]int, pkgDir, cwd string) string {
	slices.SortStableFunc(findings, func(a, b port.Finding) int {
		return cmp.Or(
			cmp.Compare(slices.Index(names, a.Rule), slices.Index(names, b.Rule)),
			cmp.Compare(rank[a.Pos.Filename], rank[b.Pos.Filename]),
			cmp.Compare(a.Pos.Line, b.Pos.Line),
			cmp.Compare(a.Pos.Column, b.Pos.Column),
		)
	})
	var b strings.Builder
	for _, f := range findings {
		pos := fmt.Sprintf("%s:%d", f.Pos.Filename, f.Pos.Line)
		if f.Pos.Column > 0 {
			pos += fmt.Sprintf(":%d", f.Pos.Column)
		}
		fmt.Fprintf(&b, "%s: %s\n", pos, f.Message)
	}
	return shortPaths(b.String(), pkgDir, cwd)
}

func shortPaths(out, dir, cwd string) string {
	for {
		if rel, err := filepath.Rel(cwd, dir); err == nil && len(rel) < len(dir) && sameDir(filepath.Join(cwd, rel), dir) {
			out = replaceLeading(out, dir, rel)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return out
		}
		dir = parent
	}
}

func sameDir(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	if errA != nil || errB != nil {
		return os.IsNotExist(errA) && os.IsNotExist(errB)
	}
	return os.SameFile(x, y)
}

func replaceLeading(s, old, repl string) string {
	if !strings.Contains(s, old) {
		return s
	}
	for _, lead := range []string{" ", "\n", "\n\t"} {
		s = strings.ReplaceAll(s, lead+old, lead+repl)
	}
	if rest, ok := strings.CutPrefix(s, old); ok {
		s = repl + rest
	}
	return s
}

func (v *vetRun) verdict(pkg string) []failBlock {
	if v == nil {
		return nil
	}
	if _, built := v.viaGo.Load(pkg); built {
		return nil
	}
	j, ok := v.jobs[pkg]
	if !ok {
		return nil
	}
	<-j.done
	if j.warn != "" {
		v.warned.Do(func() {
			v.mu.Lock()
			defer v.mu.Unlock()
			fmt.Fprintln(v.stderr, j.warn)
		})
		return nil
	}
	return j.blocks
}

func (v *vetRun) finish() {
	if v != nil {
		<-v.finished
	}
}

func (v *vetRun) builtByGo(pkgs []*load.Package) {
	if v == nil {
		return
	}
	for _, p := range pkgs {
		v.viaGo.Store(p.ImportPath, true)
	}
}

func (v *vetRun) outcome(pkg string, blocks []failBlock, json bool, stderr io.Writer) outcome {
	if !json {
		var text strings.Builder
		for _, b := range blocks {
			text.WriteString(b.text)
		}
		v.mu.Lock()
		fmt.Fprint(stderr, text.String())
		v.mu.Unlock()
	}
	return renderBuildFail(pkg, blocks, blocks[len(blocks)-1].desc)
}

type exportGate struct {
	once sync.Once
	c    chan struct{}
}

func newExportGate() *exportGate { return &exportGate{c: make(chan struct{})} }

func (g *exportGate) open() {
	if g != nil {
		g.once.Do(func() { close(g.c) })
	}
}

func (g *exportGate) wait(ctx context.Context) {
	if g == nil {
		return
	}
	select {
	case <-g.c:
	case <-ctx.Done():
	}
}

type gatedLoad struct {
	typed.KitLoad
	gate *exportGate
}

func (l gatedLoad) CompileStandard(ctx context.Context, dir string, paths []string, tests bool) (map[string][]string, error) {
	l.gate.wait(ctx)
	return l.KitLoad.CompileStandard(ctx, dir, paths, tests)
}
