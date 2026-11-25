// Package engine spreads files over parallel workers, then orders and de-duplicates the findings; it knows no language.
package engine

import (
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
)

// RunFeed calls each(w, path) for every path the producer emits, with a worker state W from newWorker that one goroutine
// owns at a time; the workers process paths while the producer still emits them.
func RunFeed[W any](feed func(emit func(string)), workers int, newWorker func() W, each func(W, string)) {
	if workers < 1 {
		workers = runtime.GOMAXPROCS(0)
	}
	ch := make(chan string, 1024)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			w := newWorker()
			for p := range ch {
				each(w, p)
			}
		})
	}
	feed(func(p string) { ch <- p })
	close(ch)
	wg.Wait()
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
