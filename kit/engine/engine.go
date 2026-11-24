// Package engine spreads files over parallel workers, then orders and de-duplicates the findings; it knows no language.
package engine

import (
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/port"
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

// Schedules maps the schedule names of the command lines to their values.
var Schedules = map[string]Schedule{"pool": Pool, "batch": PackageBatch, "shards": StaticShards, "perfile": GoroutinePerFile}

// Run calls each(w, path) for every file, with a worker state W from newWorker that one goroutine owns at a time.
func Run[W any](files []string, workers int, s Schedule, newWorker func() W, each func(W, string)) {
	if workers < 1 {
		workers = runtime.GOMAXPROCS(0)
	}
	switch s {
	case PackageBatch:
		batches(files, workers, newWorker, each)
	case StaticShards:
		shards(files, workers, newWorker, each)
	case GoroutinePerFile:
		perFile(files, workers, newWorker, each)
	default:
		pool(files, workers, newWorker, each)
	}
}

func pool[W any](files []string, workers int, newWorker func() W, each func(W, string)) {
	feedPool(func(emit func(string)) {
		for _, f := range files {
			emit(f)
		}
	}, workers, newWorker, each)
}

// RunFeed is Run with the Pool schedule for a producer that emits paths while the workers already process them.
func RunFeed[W any](feed func(emit func(string)), workers int, newWorker func() W, each func(W, string)) {
	if workers < 1 {
		workers = runtime.GOMAXPROCS(0)
	}
	feedPool(feed, workers, newWorker, each)
}

func feedPool[W any](feed func(emit func(string)), workers int, newWorker func() W, each func(W, string)) {
	ch := make(chan string, 1024)
	spawn(workers, newWorker, func(w W) {
		for p := range ch {
			each(w, p)
		}
	})(func() {
		feed(func(p string) { ch <- p })
		close(ch)
	})
}

func batches[W any](files []string, workers int, newWorker func() W, each func(W, string)) {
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
	spawn(workers, newWorker, func(w W) {
		for b := range ch {
			for _, p := range b {
				each(w, p)
			}
		}
	})(func() {
		for _, d := range order {
			ch <- dirs[d]
		}
		close(ch)
	})
}

func shards[W any](files []string, workers int, newWorker func() W, each func(W, string)) {
	var next atomic.Int64
	spawn(workers, newWorker, func(w W) {
		for i := int(next.Add(1) - 1); i < len(files); i += workers {
			each(w, files[i])
		}
	})(func() {})
}

func perFile[W any](files []string, workers int, newWorker func() W, each func(W, string)) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	for _, p := range files {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			each(newWorker(), p)
			<-sem
		}()
	}
	wg.Wait()
}

func spawn[W any](workers int, newWorker func() W, body func(W)) func(feed func()) {
	return func(feed func()) {
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				body(newWorker())
			}()
		}
		feed()
		wg.Wait()
	}
}

// OncePerPackage keeps each package-scoped finding once per directory, package name, rule and message, on the first
// file in order, a non-test file before a test file. The findings must be sorted; the result reuses their storage.
func OncePerPackage(sorted []port.Finding) []port.Finding {
	if len(sorted) == 0 {
		return nil
	}
	type key struct{ dir, pkg, rule, message string }
	test := func(f port.Finding) bool { return strings.HasSuffix(f.Pos.Filename, "_test.go") }
	keyOf := func(f port.Finding) key { return key{filepath.Dir(f.Pos.Filename), f.Package, f.Rule, f.Message} }
	best := map[key]int{}
	for i, f := range sorted {
		if f.Package == "" {
			continue
		}
		k := keyOf(f)
		if j, ok := best[k]; !ok || test(sorted[j]) && !test(f) {
			best[k] = i
		}
	}
	out := sorted[:0]
	for i, f := range sorted {
		if f.Package == "" || best[keyOf(f)] == i {
			out = append(out, f)
		}
	}
	return out
}
