package typed

import (
	"context"
	"runtime/pprof"
	"sync"

	"github.com/versatile-sh/vxc/kit/debug"
)

var (
	listSpan = debug.NewSpan("typed.list")
	spansMu  sync.Mutex
	spansBy  map[string]*debug.Span
)

func (n *node) class() string {
	switch {
	case n.pkg.Standard:
		return "std"
	case n.immutable():
		return "mod"
	}
	return "root"
}

func phaseSpan(name string) *debug.Span {
	spansMu.Lock()
	defer spansMu.Unlock()
	s := spansBy[name]
	if s == nil {
		s = debug.NewSpan(name)
		if spansBy == nil {
			spansBy = map[string]*debug.Span{}
		}
		spansBy[name] = s
	}
	return s
}

func (n *node) phase(ctx context.Context, name string, f func()) {
	n.within(ctx, name, func(context.Context) { f() })
}

func (n *node) within(ctx context.Context, name string, f func(context.Context)) {
	if !debug.Enabled() {
		f(ctx)
		return
	}
	end := n.span(name)
	pprof.Do(ctx, pprof.Labels("class", n.class(), "mode", n.mode.String(), "phase", name), f)
	end()
}

func (n *node) span(name string) func() {
	if !debug.Enabled() {
		return func() {}
	}
	return phaseSpan("typed." + n.class() + "." + n.mode.String() + "." + name).Start()
}
