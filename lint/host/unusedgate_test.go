package host

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/tools/staticcheck/unused"
)

func (g *optionGate) queued() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.queue)
}

func waitQueued(t *testing.T, g *optionGate, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for g.queued() != n {
		if time.Now().After(deadline) {
			t.Fatalf("%d runs queued, want %d", g.queued(), n)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestADifferentConfigurationIsNotStarvedByArrivalsOfTheRunningOne(t *testing.T) {
	a, b := unused.Options{FieldWritesAreUses: true}, unused.Options{ParametersAreUsed: true}
	var mu sync.Mutex
	var applied, order []string
	name := func(o unused.Options) string {
		if o == a {
			return "a"
		}
		return "b"
	}
	g := &optionGate{apply: func(o unused.Options) { applied = append(applied, name(o)) }}
	g.acquire(a)
	var wg sync.WaitGroup
	run := func(label string, opts unused.Options) {
		wg.Go(func() {
			g.acquire(opts)
			mu.Lock()
			order = append(order, label)
			mu.Unlock()
			g.release()
		})
	}
	run("b", b)
	waitQueued(t, g, 1)
	for i := range 3 {
		run([]string{"a1", "a2", "a3"}[i], a)
		waitQueued(t, g, i+2)
	}
	g.release()
	wg.Wait()
	if order[0] != "b" || !slices.Equal(slices.Sorted(slices.Values(order[1:])), []string{"a1", "a2", "a3"}) {
		t.Fatalf("runs went in the order %v: the waiting configuration b must go before the a runs that came after it", order)
	}
	if !slices.Equal(applied, []string{"a", "b", "a"}) {
		t.Fatalf("options applied %v, want [a b a]", applied)
	}
}

func TestRunsOfOneConfigurationShareTheGate(t *testing.T) {
	a := unused.Options{FieldWritesAreUses: true}
	applied := 0
	g := &optionGate{apply: func(unused.Options) { applied++ }}
	g.acquire(a)
	done := make(chan struct{})
	go func() {
		g.acquire(a)
		g.release()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("a second run with the same options waited for the first")
	}
	g.release()
	if applied != 1 {
		t.Fatalf("options applied %d times, want 1", applied)
	}
}
