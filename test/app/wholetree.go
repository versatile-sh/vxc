package app

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/resultcache"
	"github.com/versatile-sh/vxc/test/spawntrace"
	"github.com/versatile-sh/vxc/test/treestat"
)

const (
	wholeFiles  = 20000
	wholeSettle = 20 * time.Millisecond
	wholeGain   = 100 * time.Millisecond
	stopCost    = 40 * time.Microsecond
	lostRuns    = 8
	maxLosses   = 5
	wholeShare  = 32
)

type wholeTree struct {
	root    string
	skip    []string
	keys    map[string]cache.Key
	before  func() (string, bool)
	after   func() (string, bool)
	cheap   bool
	refused atomic.Bool
}

func newWholeTree(mode string, o options, ld loaded, keys map[string]cache.Key, traced map[string]cache.Key) *wholeTree {
	root := resolveLinks(o.root)
	if mode == "always" || o.remote != "" || len(traced) == 0 || root == "" || under(resolveLinks(ld.env["GOMODCACHE"]), root) {
		return nil
	}
	w := &wholeTree{root: root, keys: map[string]cache.Key{}, cheap: mode == "late"}
	for p := range traced {
		w.keys[p] = keys[p]
	}
	for _, dir := range []string{o.cacheRoot(), o.cache, ld.env["GOCACHE"]} {
		if dir != "" {
			w.skip = append(w.skip, resolveLinks(dir))
		}
	}
	w.before = sync.OnceValues(func() (string, bool) {
		now := time.Now()
		t, err := treestat.Take(w.root, wholeFiles, w.skip...)
		fresh := err == nil && t.Newest >= now.Add(-wholeSettle).UnixNano()
		why := ""
		switch {
		case err != nil:
			why = err.Error()
			w.refused.Store(true)
		case fresh:
			why = "a file was written just now"
		}
		if debug.Enabled() {
			debug.Event("test.trace", "state of the tree", why)
		}
		return t.Digest, err == nil && !fresh
	})
	w.after = sync.OnceValues(func() (string, bool) {
		t, err := treestat.Take(w.root, wholeFiles, w.skip...)
		return t.Digest, err == nil
	})
	return w
}

func under(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

func (w *wholeTree) key(pkg string) (cache.Key, bool) {
	if w == nil {
		return cache.Key{}, false
	}
	k, keyed := w.keys[pkg]
	if !keyed {
		return cache.Key{}, false
	}
	state, ok := w.before()
	return resultcache.WholeKey(k, state), ok
}

func (w *wholeTree) hit(store resultcache.Results, book func() *cost.Book, p *load.Package, rf goFlags, out *outcome) bool {
	if w == nil || w.keys[p.ImportPath] == (cache.Key{}) {
		return false
	}
	if e, ok := book().Get(p.ImportPath); !ok || e.Whole != w.keys[p.ImportPath].String() {
		return false
	}
	k, ok := w.key(p.ImportPath)
	return ok && hit(store, k, p, rf, out)
}

func (w *wholeTree) serves(pkg string, prior cost.Entry) bool {
	if w == nil || prior.Stops == 0 || prior.Leaves || prior.Lost > 0 || prior.Whole == w.keys[pkg].String() {
		return false
	}
	spent := time.Duration(prior.Stops) * stopCost
	if !w.cheap && (spent < wholeGain || spent.Seconds()*wholeShare < cmp.Or(prior.Best, prior.Seconds)) {
		return false
	}
	_, ok := w.key(pkg)
	return ok
}

func (w *wholeTree) record(pkg string, prior cost.Entry, into *cost.Entry, t *spawntrace.Trace, passed bool) {
	into.Stops, into.Whole, into.Lost, into.Losses, into.Leaves = prior.Stops, prior.Whole, prior.Lost, prior.Losses, prior.Leaves
	into.Best = min(into.Seconds, cmp.Or(prior.Best, into.Seconds))
	if t == nil {
		return
	}
	into.Stops, into.Lost, into.Leaves = t.Stops, max(prior.Lost-1, 0), leaves(t)
	if w != nil && prior.Whole != "" && prior.Whole == w.keys[pkg].String() && prior.Lost == 0 {
		lose(into)
	}
	if w != nil && w.refused.Load() {
		into.Lost = lostRuns << maxLosses
	}
	if passed {
		into.Whole = ""
	}
}

func lose(e *cost.Entry) {
	e.Lost = lostRuns << min(e.Losses, maxLosses)
	e.Losses = min(e.Losses+1, maxLosses)
}

func leaves(t *spawntrace.Trace) bool {
	return slices.ContainsFunc(t.Reads, func(r spawntrace.Read) bool {
		if r.Op != spawntrace.OpWrite {
			return false
		}
		_, err := os.Lstat(r.Path)
		return err == nil
	})
}

func (w *wholeTree) keep(store resultcache.Results, book *cost.Book, pkg string, ins []resultcache.Input, r resultcache.Result, began resultcache.Start, stderr io.Writer) {
	k, _ := w.key(pkg)
	was, _ := w.before()
	is, ok := w.after()
	e, _ := book.Get(pkg)
	why := "the tree changed while " + pkg + " ran"
	if ok && is == was {
		changed, err := store.PutUnchanged(k, ins, r, began)
		if err == nil && changed == "" {
			if e.Whole != "" {
				e.Losses = max(e.Losses-1, 0)
			}
			e.Whole, e.Lost = w.keys[pkg].String(), 0
			book.Record(pkg, e)
			return
		}
		if err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
		}
		why = changed + " changed while " + pkg + " ran"
	}
	if debug.Enabled() {
		debug.Event("test.trace", "untraced pass not stored", why)
	}
	lose(&e)
	e.Whole = ""
	book.Record(pkg, e)
}
