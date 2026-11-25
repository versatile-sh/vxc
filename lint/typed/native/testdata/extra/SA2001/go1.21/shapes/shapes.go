package shapes

import (
	"sync"

	"example.com/lib"
)

type custom struct{}

func (custom) Lock()        {}
func (custom) Unlock()      {}
func (custom) RLock(int)    {}
func (custom) RUnlock()     {}
func (custom) Other() error { return nil }

type embeds struct {
	sync.Mutex
	rw sync.RWMutex
}

func sections(mu *sync.Mutex, rw *sync.RWMutex, c custom, e *embeds, l sync.Locker, x int) {
	mu.Lock()
	mu.Unlock()

	rw.RLock()
	rw.RUnlock()

	rw.Lock()
	rw.Unlock()

	rw.RLock()
	rw.Unlock()

	mu.Lock()
	rw.Unlock()

	(mu.Lock)()
	mu.Unlock()

	mu.Lock()
	(mu.Unlock())

	c.Lock()
	c.Unlock()

	c.RLock(1)
	c.RUnlock()

	e.Lock()
	e.Unlock()

	e.rw.Lock()
	(e.rw).Unlock()

	e.rw.Lock()
	e.rw.Unlock()

	l.Lock()
	l.Unlock()

	lib.Lock()
	lib.Unlock()

	mu.Lock()
	defer mu.Unlock()

	switch x {
	case 1:
		mu.Lock()
		mu.Unlock()
	}

	func() {
		mu.Lock()
		mu.Unlock()
	}()

	if x > 0 {
		mu.Lock()
		mu.Unlock()
		mu.Unlock()
	}

	mu.Lock()
	// a comment between
	mu.Unlock()
}
