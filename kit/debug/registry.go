package debug

import (
	"context"
	"runtime/trace"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/wallclock"
)

var (
	on       atomic.Bool
	mu       sync.Mutex
	counters []*Counter
	spans    []*Span
	noop     = func() {}
	now      = wallclock.Now
)

// Enabled reports whether a debug run is active, for callers that pay for richer attribution only then.
func Enabled() bool { return on.Load() }

// Counter is a named sum with a high-water mark; it records only while a debug run is active.
type Counter struct {
	name string
	sum  atomic.Int64
	high atomic.Int64
}

// NewCounter registers a counter; call it from a package-level var.
func NewCounter(name string) *Counter {
	c := &Counter{name: name}
	mu.Lock()
	counters = append(counters, c)
	mu.Unlock()
	return c
}

// Add adds n to the sum.
func (c *Counter) Add(n int64) {
	if on.Load() {
		c.sum.Add(n)
	}
}

// Max raises the high-water mark to v when v is larger.
func (c *Counter) Max(v int64) {
	if !on.Load() {
		return
	}
	for {
		cur := c.high.Load()
		if v <= cur || c.high.CompareAndSwap(cur, v) {
			return
		}
	}
}

// Span is a named phase timer that also opens a runtime/trace region of the same name.
type Span struct {
	name  string
	open  atomic.Int64
	count atomic.Int64
	total atomic.Int64
	high  atomic.Int64
}

// NewSpan registers a span; call it from a package-level var.
func NewSpan(name string) *Span {
	s := &Span{name: name}
	mu.Lock()
	spans = append(spans, s)
	mu.Unlock()
	return s
}

// Start begins one measurement and returns the function that ends it; it allocates nothing while debug is off.
func (s *Span) Start() func() {
	if !on.Load() {
		return noop
	}
	region := trace.StartRegion(context.TODO(), s.name)
	began := now()
	s.open.Add(1)
	return func() {
		d := int64(since(began))
		region.End()
		s.open.Add(-1)
		s.count.Add(1)
		s.total.Add(d)
		for {
			cur := s.high.Load()
			if d <= cur || s.high.CompareAndSwap(cur, d) {
				return
			}
		}
	}
}

func reset() {
	mu.Lock()
	defer mu.Unlock()
	configs = nil
	events = nil
	for _, c := range counters {
		c.sum.Store(0)
		c.high.Store(0)
	}
	for _, s := range spans {
		s.count.Store(0)
		s.total.Store(0)
		s.high.Store(0)
	}
}

func counterRows() []CounterRow {
	mu.Lock()
	defer mu.Unlock()
	var rows []CounterRow
	for _, c := range counters {
		if sum, high := c.sum.Load(), c.high.Load(); sum != 0 || high != 0 {
			rows = append(rows, CounterRow{Name: c.name, Sum: sum, Max: high})
		}
	}
	slices.SortFunc(rows, func(a, b CounterRow) int { return strings.Compare(a.Name, b.Name) })
	return rows
}

func spanRows() []SpanRow {
	mu.Lock()
	defer mu.Unlock()
	var rows []SpanRow
	for _, s := range spans {
		if n := s.count.Load(); n != 0 {
			rows = append(rows, SpanRow{Name: s.name, Count: n, TotalS: time.Duration(s.total.Load()).Seconds(), MaxS: time.Duration(s.high.Load()).Seconds()})
		}
	}
	slices.SortFunc(rows, func(a, b SpanRow) int { return strings.Compare(a.Name, b.Name) })
	return rows
}

func since(t time.Time) time.Duration { return now().Sub(t) }
