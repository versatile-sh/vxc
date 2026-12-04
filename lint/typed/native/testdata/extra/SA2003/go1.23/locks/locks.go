package locks

import "sync"

type S struct {
	sync.Mutex
	rw sync.RWMutex
}

type G[T any] struct {
	mu sync.Mutex
	v  T
}

func (g *G[T]) Get() T {
	g.mu.Lock()
	defer g.mu.Lock()
	return g.v
}

func embedded(s *S) {
	s.Lock()
	defer s.Lock()
	s.rw.RLock()
	defer s.rw.RLock()
	s.rw.Lock()
	defer s.rw.Lock()
}

func different(a, b *sync.Mutex) {
	a.Lock()
	defer b.Lock()
}

func closure(m *sync.Mutex) {
	func() {
		m.Lock()
		defer m.Lock()
	}()
	go func() {
		m.Lock()
		defer m.Unlock()
	}()
}

func locker(l sync.Locker) {
	l.Lock()
	defer l.Lock()
}

func methodValue(m *sync.Mutex) {
	lock := m.Lock
	lock()
	defer m.Lock()
}

func use() {
	var g G[int]
	_ = g.Get()
}

var (
	global   sync.Mutex
	globalRW sync.RWMutex
)

func globals() {
	func() {
		global.Lock()
		defer global.Lock()
	}()
	globalRW.RLock()
	defer globalRW.RLock()
}

func genericGlobal[T any](v T) T {
	global.Lock()
	defer global.Lock()
	return v
}

func useGlobal() { _ = genericGlobal(1) }
