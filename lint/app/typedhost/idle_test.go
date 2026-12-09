package typedhost

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"
)

type fakeTimer struct {
	pending []func()
	stopped int
}

func (f *fakeTimer) after(_ time.Duration, fn func()) func() bool {
	i := len(f.pending)
	f.pending = append(f.pending, fn)
	return func() bool {
		f.stopped++
		f.pending[i] = nil
		return true
	}
}

func (f *fakeTimer) fireAll() {
	for _, fn := range slices.Clone(f.pending) {
		if fn != nil {
			fn()
		}
	}
}

func TestIdleReleaseRunsOnceAfterTheDelay(t *testing.T) {
	ft, busy, n := &fakeTimer{}, &sync.Mutex{}, 0
	r := newIdleRelease(context.Background(), ft.after, func() { n++ }, busy)
	r.arm()
	if n != 0 {
		t.Fatalf("released before the delay: %d", n)
	}
	ft.fireAll()
	ft.fireAll()
	if n != 1 {
		t.Fatalf("releases after the delay = %d, want 1", n)
	}
}

func TestIdleReleaseIsCancelledByARequest(t *testing.T) {
	ft, busy, n := &fakeTimer{}, &sync.Mutex{}, 0
	r := newIdleRelease(context.Background(), ft.after, func() { n++ }, busy)
	r.arm()
	stale := ft.pending[0]
	r.disarm()
	stale()
	ft.fireAll()
	if n != 0 {
		t.Fatalf("released after a request cancelled it: %d", n)
	}
}

func TestIdleReleaseNeverRunsDuringARequest(t *testing.T) {
	ft, busy, n := &fakeTimer{}, &sync.Mutex{}, 0
	r := newIdleRelease(context.Background(), ft.after, func() { n++ }, busy)
	r.arm()
	busy.Lock()
	ft.fireAll()
	busy.Unlock()
	if n != 0 {
		t.Fatalf("released while a request held the run lock: %d", n)
	}
}

func TestIdleReleaseStopsAfterShutdown(t *testing.T) {
	ft, busy, n := &fakeTimer{}, &sync.Mutex{}, 0
	ctx, cancel := context.WithCancel(context.Background())
	r := newIdleRelease(ctx, ft.after, func() { n++ }, busy)
	r.arm()
	cancel()
	ft.fireAll()
	if n != 0 {
		t.Fatalf("released after shutdown: %d", n)
	}
}

func TestIdleReleaseHoldsTheRunLockWhileReleasing(t *testing.T) {
	ft, busy := &fakeTimer{}, &sync.Mutex{}
	held := false
	r := newIdleRelease(context.Background(), ft.after, func() { held = !busy.TryLock() }, busy)
	r.arm()
	ft.fireAll()
	if !held {
		t.Fatal("release ran without holding the run lock, so a request could start mid-release")
	}
}
