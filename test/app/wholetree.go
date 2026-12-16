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
	own     string
	apart   *wholeTree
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
	w.look()
	if own := ownFolder(root, o.ownFolder); own != "" {
		w.own = own
		w.apart = &wholeTree{root: root, skip: append(slices.Clone(w.skip), own)}
		w.apart.look()
	}
	return w
}

func ownFolder(root, dir string) string {
	if !filepath.IsAbs(dir) {
		return ""
	}
	dir = filepath.Join(resolveLinks(filepath.Dir(dir)), filepath.Base(dir))
	if dir == root || !under(dir, root) || resolveLinks(dir) != dir {
		return ""
	}
	return dir
}

func (w *wholeTree) of(e cost.Entry) *wholeTree {
	if w.own != "" && e.Unread == w.own {
		return w.apart
	}
	return w
}

func (w *wholeTree) unread(t *spawntrace.Trace) string {
	if w == nil || w.own == "" || slices.ContainsFunc(t.Reads, func(r spawntrace.Read) bool {
		return under(r.Path, w.own) || under(resolveLinks(r.Path), w.own)
	}) {
		return ""
	}
	return w.own
}

func (w *wholeTree) look() {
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
}

func under(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

func (w *wholeTree) key(pkg string, e cost.Entry) (cache.Key, bool) {
	if w == nil {
		return cache.Key{}, false
	}
	k, keyed := w.keys[pkg]
	if !keyed {
		return cache.Key{}, false
	}
	at := w.of(e)
	state, ok := at.before()
	if at != w {
		state += " without " + w.own
	}
	return resultcache.WholeKey(k, state), ok
}

func (w *wholeTree) hit(store resultcache.Results, book func() *cost.Book, p *load.Package, rf goFlags, out *outcome) bool {
	if w == nil || w.keys[p.ImportPath] == (cache.Key{}) {
		return false
	}
	e, ok := book().Get(p.ImportPath)
	if !ok || e.Whole != w.keys[p.ImportPath].String() {
		return false
	}
	k, ok := w.key(p.ImportPath, e)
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
	_, ok := w.key(pkg, prior)
	return ok
}

func (w *wholeTree) record(pkg string, prior cost.Entry, into *cost.Entry, t *spawntrace.Trace, passed bool) {
	into.Stops, into.Whole, into.Lost, into.Losses, into.Leaves, into.Unread = prior.Stops, prior.Whole, prior.Lost, prior.Losses, prior.Leaves, prior.Unread
	into.Best = min(into.Seconds, cmp.Or(prior.Best, into.Seconds))
	if t == nil {
		return
	}
	into.Stops, into.Lost, into.Leaves, into.Unread = t.Stops, max(prior.Lost-1, 0), leaves(t), w.unread(t)
	if w != nil && prior.Whole != "" && prior.Whole == w.keys[pkg].String() && prior.Lost == 0 {
		lose(into)
	}
	if w != nil && (w.refused.Load() || w.apart != nil && w.apart.refused.Load()) {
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
	e, _ := book.Get(pkg)
	k, _ := w.key(pkg, e)
	was, _ := w.of(e).before()
	is, ok := w.of(e).after()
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
