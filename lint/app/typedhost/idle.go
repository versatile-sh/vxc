package typedhost

import (
	"context"
	"sync"
	"time"
)

const idleReleaseDelay = time.Second

type afterFunc func(d time.Duration, f func()) (stop func() bool)

func timerAfter(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop }

type idleRelease struct {
	ctx     context.Context
	after   afterFunc
	release func()
	busy    *sync.Mutex
	mu      sync.Mutex
	gen     uint64
	stop    func() bool
}

func newIdleRelease(ctx context.Context, after afterFunc, release func(), busy *sync.Mutex) *idleRelease {
	return &idleRelease{ctx: ctx, after: after, release: release, busy: busy}
}

func (r *idleRelease) arm() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gen++
	gen := r.gen
	if r.stop != nil {
		r.stop()
	}
	r.stop = r.after(idleReleaseDelay, func() { r.fire(gen) })
}

func (r *idleRelease) disarm() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gen++
	if r.stop != nil {
		r.stop()
		r.stop = nil
	}
}

func (r *idleRelease) fire(gen uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if gen != r.gen || r.ctx.Err() != nil || !r.busy.TryLock() {
		return
	}
	defer r.busy.Unlock()
	r.gen++
	r.stop = nil
	r.release()
}
