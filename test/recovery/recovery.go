// Package recovery turns a panic in any goroutine of one app.Test call into an error the caller reads, so a host process
// that runs the engine in process does not crash with it.
package recovery

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
)

// Sink collects the panics of the goroutines started under it and cancels their context on the first.
type Sink struct {
	mu     sync.Mutex
	panics []string
	cancel context.CancelFunc
}

type key struct{}

var fallback = &Sink{}

// With returns a context whose Go calls report to the returned sink, and that the first panic cancels.
func With(ctx context.Context) (context.Context, *Sink) {
	ctx, cancel := context.WithCancel(ctx)
	s := &Sink{cancel: cancel}
	return context.WithValue(ctx, key{}, s), s
}

func sinkOf(ctx context.Context) *Sink {
	if ctx != nil {
		if s, ok := ctx.Value(key{}).(*Sink); ok {
			return s
		}
	}
	return fallback
}

// Add records a recovered panic with the stack of the goroutine that raised it.
func (s *Sink) Add(r any) {
	s.mu.Lock()
	s.panics = append(s.panics, fmt.Sprintf("panic: %v\n%s", r, debug.Stack()))
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Report returns and clears every recorded panic, those of goroutines started with no sink included, or "" when none.
func (s *Sink) Report() string {
	var all []string
	for _, x := range []*Sink{s, fallback} {
		x.mu.Lock()
		all = append(all, x.panics...)
		x.panics = nil
		x.mu.Unlock()
	}
	return strings.Join(all, "\n")
}

// Go runs f in a new goroutine and records a panic of f in the sink of ctx, after f's own defers have run.
func Go(ctx context.Context, f func()) {
	go func() {
		defer Catch(ctx)
		f()
	}()
}

// Catch records the panic being raised, if any; call it as the first deferred call of a goroutine.
func Catch(ctx context.Context) {
	if r := recover(); r != nil {
		sinkOf(ctx).Add(r)
	}
}

// CatchDetached is Catch for a goroutine that has no context; the panic reaches the next Report of any sink.
func CatchDetached() {
	if r := recover(); r != nil {
		fallback.Add(r)
	}
}

// GoDetached is Go for a goroutine that has no context; see CatchDetached.
func GoDetached(f func()) {
	go func() {
		defer CatchDetached()
		f()
	}()
}
