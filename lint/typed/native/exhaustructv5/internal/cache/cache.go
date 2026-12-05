// Package cache is a concurrent map that computes each missing value once.
package cache

import "sync"

// Cache is a concurrent map that computes each missing value once.
type Cache[K comparable, V any] struct {
	entries map[K]V

	pending map[K]*computation[V]
	mu      sync.RWMutex
}

type computation[V any] struct {
	done   chan struct{}
	value  V
	filled bool
}

// New returns an empty cache sized for initialCapacity entries.
func New[K comparable, V any](initialCapacity int) *Cache[K, V] {
	return &Cache[K, V]{
		entries: make(map[K]V, initialCapacity),
		pending: make(map[K]*computation[V]),
	}
}

// Get returns the value stored for key.
func (c *Cache[K, V]) Get(key K) (v V, ok bool) {
	c.mu.RLock()

	v, ok = c.entries[key]

	c.mu.RUnlock()

	return v, ok
}

// Peek returns the value stored for key, as Get does.
func (c *Cache[K, V]) Peek(key K) (v V, ok bool) {
	c.mu.RLock()

	v, ok = c.entries[key]

	c.mu.RUnlock()

	return v, ok
}

// Set stores value for key.
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()

	c.entries[key] = value

	c.mu.Unlock()
}

// GetOrSet returns the value for key, computing it once when absent.
func (c *Cache[K, V]) GetOrSet(key K, compute func() V) V {
	for {
		if v, ok := c.Get(key); ok {
			return v
		}

		c.mu.Lock()

		if v, ok := c.entries[key]; ok {
			c.mu.Unlock()

			return v
		}

		if pending, ok := c.pending[key]; ok {
			c.mu.Unlock()

			<-pending.done

			if pending.filled {
				return pending.value
			}

			continue
		}

		pending := &computation[V]{done: make(chan struct{})}

		c.pending[key] = pending

		c.mu.Unlock()

		return c.fill(key, pending, compute)
	}
}

func (c *Cache[K, V]) fill(key K, pending *computation[V], compute func() V) (v V) {
	defer func() {
		c.mu.Lock()

		if pending.filled {
			if stored, ok := c.entries[key]; ok {
				pending.value = stored
			} else {
				c.entries[key] = pending.value
			}
		}

		delete(c.pending, key)

		c.mu.Unlock()

		close(pending.done)

		v = pending.value
	}()

	pending.value = compute()
	pending.filled = true

	return pending.value
}
