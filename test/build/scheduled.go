package build

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/vxc/test/sched"
)

const maxBackendConcurrency = 4

var incomplete = []string{"bytes", "internal/poll", "net", "os", "runtime/metrics", "runtime/pprof", "runtime/trace", "sync", "syscall", "time"}

type schedBatch struct {
	work     string
	cancel   context.CancelFunc
	finished chan struct{}
	nodes    map[string]*schedNode
	running  atomic.Int32
	budget   int
	c        compiler
	env      map[string]string
	tags     []string
}

type schedNode struct {
	pkg  *Node
	done chan struct{}
	once sync.Once
	out  string
	err  error
}

func (n *schedNode) settle(out string, err error) {
	n.once.Do(func() {
		n.out, n.err = out, err
		close(n.done)
	})
}

func (s *schedBatch) export(path string) string {
	n, ok := s.nodes[path]
	if !ok {
		return ""
	}
	<-n.done
	if n.err != nil {
		return ""
	}
	return n.out
}

// Close stops the dependency compiles still running and removes their archives; a batch go listed has nothing to stop.
func (b *Batch) Close() {
	if b == nil || b.sched == nil {
		return
	}
	b.sched.cancel()
	<-b.sched.finished
	_ = os.RemoveAll(b.sched.work)
}

func (in Instrument) scheduledBlocker() string {
	switch {
	case in.Cover != nil:
		return "coverage"
	case in.Fuzz:
		return "fuzzing"
	case in.Race:
		return "-race"
	case in.Trimpath:
		return "-trimpath"
	case in.PGO != "" && in.PGO != "off":
		return "profile-guided optimization"
	case len(in.Gcflags) > 0 || len(in.Asmflags) > 0:
		return "-gcflags or -asmflags"
	}
	return ""
}

// ResolveScheduled loads the package graph with go list and no build, then compiles every dependency itself as soon as its imports exist,
// longest path first, so that each test binary links the moment its own inputs are ready. A graph it cannot build yet returns ErrUnsupported with the reason.
func ResolveScheduled(ctx context.Context, dir string, env []string, in Instrument, pkgs []Package, objs *Objects) (*Batch, error) {
	if reason := in.scheduledBlocker(); reason != "" {
		return nil, fmt.Errorf("%w: scheduled build: %s", ErrUnsupported, reason)
	}
	vals, err := goEnv(ctx, dir, env, toolEnv...)
	if err != nil {
		return nil, err
	}
	b := &Batch{env: vals, deps: map[string]listed{}, tests: func() (map[string]listed, error) { return nil, nil }}
	tested := make([]string, len(pkgs))
	for i, p := range pkgs {
		tested[i] = p.ImportPath
	}
	if len(tested) == 0 {
		return b, nil
	}
	flags, err := in.listFlags(vals["GOOS"], vals["GOARCH"], dir)
	if err != nil {
		return nil, err
	}
	g, err := LoadGraph(ctx, dir, env, flags, tested)
	if err != nil {
		return nil, err
	}
	nodes, err := schedulable(g, tested)
	if err != nil {
		return nil, err
	}
	godebugs := map[string]listed{}
	for _, t := range tested {
		if n, ok := g.Node(t + ".test"); ok {
			godebugs[t+".test"] = listed{ImportPath: n.ImportPath, DefaultGODEBUG: n.GODEBUG}
		}
	}
	b.tests = func() (map[string]listed, error) { return godebugs, nil }
	for id := range nodes {
		b.deps[id] = listed{ImportPath: id, Deps: g.Deps(id)}
	}
	parent := os.TempDir()
	if objs != nil {
		parent = objs.Dir()
		if err := os.MkdirAll(parent, 0o750); err != nil {
			return nil, err
		}
	}
	work, err := os.MkdirTemp(parent, ".work-")
	if err != nil {
		return nil, err
	}
	run, cancel := context.WithCancel(ctx)
	s := &schedBatch{work: work, cancel: cancel, finished: make(chan struct{}), nodes: nodes, budget: max(1, runtime.GOMAXPROCS(0)), env: vals, tags: in.fileTags()}
	s.c = compiler{tools: vals["GOTOOLDIR"], work: work, env: env, flags: in.compileFlags(), nodwarf: true, objs: objs}
	b.sched = s
	go s.start(run, g)
	return b, nil
}

func schedulable(g *Graph, tested []string) (map[string]*schedNode, error) {
	skip := map[string]bool{}
	for _, t := range tested {
		skip[t+".test"] = true
	}
	nodes := map[string]*schedNode{}
	for _, id := range g.Order() {
		n, _ := g.Node(id)
		if n.ForTest != "" || strings.Contains(id, " [") || skip[id] {
			continue
		}
		switch {
		case n.Error != nil:
			return nil, fmt.Errorf("%w: scheduled build: package %s: %s", ErrUnsupported, id, strings.TrimSpace(n.Error.Err))
		case len(n.CgoFiles)+len(n.CFiles)+len(n.CXXFiles)+len(n.SysoFiles) > 0:
			return nil, fmt.Errorf("%w: scheduled build: cgo or C sources in the closure (%s)", ErrUnsupported, id)
		case len(n.EmbedFiles) > 0:
			return nil, fmt.Errorf("%w: scheduled build: embedded files in the closure (%s)", ErrUnsupported, id)
		case len(n.ImportMap) > 0:
			return nil, fmt.Errorf("%w: scheduled build: vendored imports in the closure (%s)", ErrUnsupported, id)
		}
		nodes[id] = &schedNode{pkg: n, done: make(chan struct{})}
	}
	for id, n := range nodes {
		for _, imp := range n.pkg.Imports {
			if _, ok := nodes[imp]; !ok && imp != "C" {
				return nil, fmt.Errorf("%w: scheduled build: %s imports %s, which go list did not report", ErrUnsupported, id, imp)
			}
		}
	}
	return nodes, nil
}

func (s *schedBatch) start(ctx context.Context, g *Graph) {
	defer close(s.finished)
	tasks := make([]sched.Task, 0, len(s.nodes))
	for _, id := range g.Order() {
		n, ok := s.nodes[id]
		if !ok {
			continue
		}
		if id == "unsafe" {
			n.settle("", nil)
			continue
		}
		var deps []string
		for _, imp := range n.pkg.Imports {
			if imp != "unsafe" {
				deps = append(deps, imp)
			}
		}
		tasks = append(tasks, sched.Task{ID: id, Deps: deps, Cost: sourceBytes(n.pkg), Weight: 1, Run: func(ctx context.Context) error {
			out, err := s.compile(ctx, n.pkg)
			n.settle(out, err)
			return err
		}})
	}
	_, _ = sched.Run(ctx, tasks, s.budget)
	for _, n := range s.nodes {
		n.settle("", errors.New("skipped: a dependency did not build"))
	}
}

func sourceBytes(n *Node) float64 {
	var total int64
	for _, f := range slices.Concat(n.GoFiles, n.SFiles) {
		if info, err := os.Stat(filepath.Join(n.Dir, f)); err == nil {
			total += info.Size()
		}
	}
	return float64(total)
}

func (s *schedBatch) concurrency() int {
	running := int(s.running.Load())
	return min(maxBackendConcurrency, max(1, s.budget/max(1, running)))
}

func nodeLang(n *Node) string {
	if n.Standard || n.Module == nil {
		return ""
	}
	v := n.Module.GoVersion
	if v == "" {
		v = "1.16"
	}
	return lang(v)
}

func (s *schedBatch) compile(ctx context.Context, n *Node) (string, error) {
	c := s.c
	cfg := importcfg{}
	for _, imp := range n.Imports {
		if imp == "unsafe" {
			continue
		}
		cfg[imp] = s.nodes[imp].out
	}
	name := strings.NewReplacer("/", "_", ".", "_").Replace(n.ImportPath)
	out := filepath.Join(s.work, name+".a")
	cf := filepath.Join(s.work, name+".importcfg")
	if err := cfg.write(cf); err != nil {
		return "", err
	}
	u := asmUnit{pkg: n.ImportPath, dir: n.Dir, obj: filepath.Join(s.work, name+".obj"), sfiles: n.SFiles, tags: s.tags, std: n.Standard}
	args := []string{"-p", n.ImportPath}
	if n.Standard {
		args = append(args, "-std")
	}
	if l := nodeLang(n); l != "" {
		args = append(args, "-lang="+l)
	}
	if u.complete() && !(n.Standard && slices.Contains(incomplete, n.ImportPath)) {
		args = append(args, "-complete")
	}
	args = append(args, "-nolocalimports", "-dwarf=false", "-pack")
	args = slices.Concat(args, c.flags)
	files := abs(n.Dir, n.GoFiles)
	keyArgs := slices.Concat(args, []string{"-trimpath", c.trimpath(n.ImportPath, "$WORK")})
	keyFiles := files
	if len(n.SFiles) > 0 && c.objs != nil {
		id, err := c.objs.toolID(c.tools, "asm", c.env)
		if err != nil {
			return "", err
		}
		keyArgs = append(keyArgs, "asm="+id)
		keyFiles = slices.Concat(files, abs(n.Dir, n.SFiles), abs(n.Dir, n.HFiles))
	}
	hit, keep := c.cached(ctx, n.ImportPath, cfg, keyArgs, keyFiles, out)
	if hit {
		return out, nil
	}
	extra, err := c.prepareAsm(ctx, u, s.env)
	if err != nil {
		return "", err
	}
	if len(extra) > 0 {
		args = append(args, extra...)
	}
	s.running.Add(1)
	defer s.running.Add(-1)
	if k := s.concurrency(); k > 1 {
		args = append(args, "-c="+strconv.Itoa(k))
	}
	if err := c.run(ctx, n.ImportPath, "compile", slices.Concat([]string{"-o", out, "-importcfg", cf, "-trimpath", c.trimpath(n.ImportPath, c.work)}, args, files)); err != nil {
		return "", err
	}
	if err := c.finishAsm(ctx, u, s.env, out); err != nil {
		return "", err
	}
	keep()
	return out, nil
}
