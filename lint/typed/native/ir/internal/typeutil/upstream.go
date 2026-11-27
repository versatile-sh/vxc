package typeutil

import (
	"go/types"
	_ "unsafe"

	"golang.org/x/tools/go/types/typeutil"
)

// MethodSetCache is x/tools' method set cache.
type MethodSetCache = typeutil.MethodSetCache

// Hasher is x/tools' type hasher.
type Hasher = typeutil.Hasher

// IntuitiveMethodSet returns the method set of T as x/tools computes it, with the methods of *T for a T that is no
// pointer.
func IntuitiveMethodSet(T types.Type, msets *MethodSetCache) []*types.Selection {
	return typeutil.IntuitiveMethodSet(T, msets)
}

// MakeHasher returns a new type hasher.
func MakeHasher() Hasher {
	return typeutil.MakeHasher()
}

// Map is x/tools' map keyed by type identity, with values of type V.
type Map[V any] struct {
	m typeutil.Map
}

// At returns the value of key and whether it was there.
func (m *Map[V]) At(key types.Type) (V, bool) {
	v := m.m.At(key)
	if v == nil {
		var zero V
		return zero, false
	} else {
		return v.(V), true
	}
}

// Set stores value under key.
func (m *Map[V]) Set(key types.Type, value V) { m.m.Set(key, value) }

// Len returns the number of entries.
func (m *Map[V]) Len() int { return m.m.Len() }

// String renders a Map as text, as WriteFunction prints it.
func (m *Map[V]) String() string { return m.m.String() }

// SetHasher sets the hasher the map uses.
func (m *Map[V]) SetHasher(h typeutil.Hasher) { m.m.SetHasher(h) }
