package app

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
)

type earlyCompile struct {
	bins      string
	dst       string
	cancel    context.CancelFunc
	done      chan struct{}
	err       error
	stopWatch func()
	mu        sync.Mutex
	seen      []string
	found     func(string)
}

func cacheCold(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err != nil && os.IsNotExist(err) || err == nil && len(entries) == 0
}

func startEarly(ctx context.Context, dir string, o options, env map[string]string) *earlyCompile {
	if os.Getenv("VXTEST_EARLY") == "off" || !o.all || o.dry || len(o.patterns) == 0 || o.cache == "" || o.remote != "" || o.res.shards > 0 || len(o.runs) > 0 || compileOnly(o.goFlags) || !cacheCold(o.cache) {
		return nil
	}
	rf := flagsFrom(env, o.goFlags)
	if !rf.cacheable {
		return nil
	}
	bins, err := o.binaries().scratch()
	if err != nil {
		return nil
	}
	dst := filepath.Join(bins, "early")
	if os.MkdirAll(dst, 0o750) != nil {
		_ = os.RemoveAll(bins)
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	e := &earlyCompile{bins: bins, dst: dst, cancel: cancel, done: make(chan struct{})}
	e.stopWatch = watchDir(dst, e.arrived)
	go func() {
		defer close(e.done)
		_, e.err = compileTests(ctx, dir, o, rf, stripped(env["GOFLAGS"]), dst, o.patterns, true)
	}()
	return e
}

func (e *earlyCompile) arrived(name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.found != nil {
		e.found(name)
		return
	}
	e.seen = append(e.seen, name)
}

func (e *earlyCompile) attach(found func(string)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, name := range e.seen {
		found(name)
	}
	e.seen, e.found = nil, found
}

func (e *earlyCompile) scratchOr(kept binaries) (string, error) {
	if e != nil {
		return e.bins, nil
	}
	return kept.scratch()
}

func (e *earlyCompile) wait() error {
	<-e.done
	e.stopWatch()
	return e.err
}

func (e *earlyCompile) close() {
	if e == nil {
		return
	}
	e.cancel()
	<-e.done
	e.stopWatch()
	_ = os.RemoveAll(e.bins)
}

func earlyFits(e *earlyCompile, link []*load.Package) bool {
	return e != nil && len(batches(link)) == 1
}
