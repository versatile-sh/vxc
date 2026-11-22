// Package service runs syntax rules over many files in parallel and returns findings in a fixed order.
package service

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/go-versatile/port"
)

// Schedule is how files are spread over the workers; every schedule yields the same findings.
type Schedule int

const (
	// Pool feeds files to a fixed set of workers through one channel; the default.
	Pool Schedule = iota
	// PackageBatch sends one directory at a time to the pool.
	PackageBatch
	// StaticShards gives worker i every file whose index is i modulo the worker count.
	StaticShards
	// GoroutinePerFile starts one goroutine per file behind a semaphore of the worker count.
	GoroutinePerFile
)

// Loader reads one file, returning false when it is excluded from the build.
type Loader func(path string) ([]byte, bool, error)

// Filter rewrites the findings of one file after every rule ran: it may drop findings, change their severity or add some.
// It runs on the worker's goroutine, so it must be safe for concurrent use.
type Filter func(f port.File, fset *token.FileSet, found []port.Finding) []port.Finding

// Options selects the rules, the loader, the worker count and the schedule of one run; Module maps a file to its import path.
// Filter, when set, post-processes each file's findings.
type Options struct {
	Rules    []port.SyntaxRule
	Load     Loader
	Workers  int
	Schedule Schedule
	Module   Module
	Filter   Filter
}

// Module is the absolute root directory and the module path read from its go.mod; the zero value leaves PkgPath empty.
type Module struct {
	Root string
	Path string
}

// Rel returns the directory of file relative to the module root, "" at the root, or false when the file is outside the module.
func (m Module) Rel(file string) (string, bool) {
	if m.Path == "" {
		return "", false
	}
	rel, err := filepath.Rel(m.Root, filepath.Dir(file))
	rel = filepath.ToSlash(rel)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	if rel == "." {
		rel = ""
	}
	return rel, true
}

// PkgPath returns the import path of the package that holds file, or "" when the file is outside the module.
func (m Module) PkgPath(file string) string {
	rel, ok := m.Rel(file)
	switch {
	case !ok:
		return ""
	case rel == "":
		return m.Path
	}
	return m.Path + "/" + rel
}

// Result is the sorted findings and errors of a run with the counts that explain them.
type Result struct {
	Findings []port.Finding
	Files    int
	Excluded int
	Bytes    int64
	Errors   []*FileError
}

// FileError is a file that failed to load or parse; Error is the underlying message.
type FileError struct {
	Path string
	Err  error
}

// Error returns the underlying message.
func (e *FileError) Error() string { return e.Err.Error() }

// Unwrap returns the underlying error.
func (e *FileError) Unwrap() error { return e.Err }

type run struct {
	opts     Options
	cwd      string
	mu       sync.Mutex
	res      Result
	excluded atomic.Int64
	bytes    atomic.Int64
}

// Lint parses every file once, runs every rule on it, and returns the findings sorted by position.
func Lint(files []string, opts Options) Result {
	if opts.Workers < 1 {
		opts.Workers = runtime.GOMAXPROCS(0)
	}
	r := &run{opts: opts}
	r.cwd, _ = os.Getwd()
	r.res.Files = len(files)
	switch opts.Schedule {
	case PackageBatch:
		r.batches(files)
	case StaticShards:
		r.shards(files)
	case GoroutinePerFile:
		r.perFile(files)
	default:
		r.pool(files)
	}
	r.res.Excluded = int(r.excluded.Load())
	r.res.Bytes = r.bytes.Load()
	slices.SortFunc(r.res.Errors, func(a, b *FileError) int { return strings.Compare(a.Path, b.Path) })
	port.SortFindings(r.res.Findings)
	r.res.Findings = oncePerPackage(r.res.Findings)
	return r.res
}

func oncePerPackage(sorted []port.Finding) []port.Finding {
	type key struct{ dir, pkg, rule, message string }
	test := func(f port.Finding) bool { return strings.HasSuffix(f.Pos.Filename, "_test.go") }
	keyOf := func(f port.Finding) key { return key{filepath.Dir(f.Pos.Filename), f.Package, f.Rule, f.Message} }
	best := map[key]int{}
	for i, f := range sorted {
		if j, ok := best[keyOf(f)]; f.Package != "" && (!ok || test(sorted[j]) && !test(f)) {
			best[keyOf(f)] = i
		}
	}
	var out []port.Finding
	for i, f := range sorted {
		if f.Package == "" || best[keyOf(f)] == i {
			out = append(out, f)
		}
	}
	return out
}

func (r *run) pool(files []string) {
	ch := make(chan string, 1024)
	r.workers(func(fset *token.FileSet) {
		for p := range ch {
			r.file(fset, p)
		}
	})(func() {
		for _, f := range files {
			ch <- f
		}
		close(ch)
	})
}

func (r *run) batches(files []string) {
	var order []string
	dirs := map[string][]string{}
	for _, p := range files {
		d := filepath.Dir(p)
		if _, ok := dirs[d]; !ok {
			order = append(order, d)
		}
		dirs[d] = append(dirs[d], p)
	}
	ch := make(chan []string, len(order))
	r.workers(func(fset *token.FileSet) {
		for b := range ch {
			for _, p := range b {
				r.file(fset, p)
			}
		}
	})(func() {
		for _, d := range order {
			ch <- dirs[d]
		}
		close(ch)
	})
}

func (r *run) shards(files []string) {
	var next atomic.Int64
	n := r.opts.Workers
	r.workers(func(fset *token.FileSet) {
		w := int(next.Add(1) - 1)
		for i := w; i < len(files); i += n {
			r.file(fset, files[i])
		}
	})(func() {})
}

func (r *run) perFile(files []string) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, r.opts.Workers)
	for _, p := range files {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			r.file(token.NewFileSet(), p)
			<-sem
		}()
	}
	wg.Wait()
}

func (r *run) workers(body func(*token.FileSet)) func(feed func()) {
	return func(feed func()) {
		var wg sync.WaitGroup
		for range r.opts.Workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				body(token.NewFileSet())
			}()
		}
		feed()
		wg.Wait()
	}
}

func (r *run) file(fset *token.FileSet, path string) {
	src, ok, err := r.opts.Load(path)
	if err != nil {
		r.fail(path, fmt.Errorf("%s: %w", path, err))
		return
	}
	if !ok {
		r.excluded.Add(1)
		return
	}
	r.bytes.Add(int64(len(src)))
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		r.fail(path, err)
		return
	}
	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(r.cwd, abs)
	}
	rel, _ := r.opts.Module.Rel(abs)
	in := port.File{AST: f, Src: src, Test: strings.HasSuffix(path, "_test.go"), Path: path, PkgPath: r.opts.Module.PkgPath(abs), Rel: rel, Module: r.opts.Module.Path}
	var local []port.Finding
	for _, rule := range r.opts.Rules {
		name := rule.Name()
		rule.Check(in, func(pos token.Pos, format string, args ...any) {
			local = append(local, port.Finding{Pos: fset.Position(pos), Rule: name, Message: fmt.Sprintf(format, args...)})
		})
		if pr, ok := rule.(port.PackageRule); ok {
			pr.CheckPackage(in, func(pos token.Pos, format string, args ...any) {
				local = append(local, port.Finding{Pos: fset.Position(pos), Rule: name, Message: fmt.Sprintf(format, args...), Package: f.Name.Name})
			})
		}
	}
	if r.opts.Filter != nil {
		local = r.opts.Filter(in, fset, local)
	}
	if len(local) == 0 {
		return
	}
	r.mu.Lock()
	r.res.Findings = append(r.res.Findings, local...)
	r.mu.Unlock()
}

func (r *run) fail(path string, err error) {
	r.mu.Lock()
	r.res.Errors = append(r.res.Errors, &FileError{Path: path, Err: err})
	r.mu.Unlock()
}
