package shapes

import (
	"testing"
	tt "testing"
)

type B = testing.B

type MyB testing.B

type S struct {
	*testing.B
	N int
}

type holder struct{ b *testing.B }

func BenchmarkShapes(b *testing.B) {
	b.N = 1
	(b).N = 2
	(b.N) = 3
	b.N += 1
	b.N++
	b.N, b.N = 1, 2
	var a *B
	a.N = 1
	var c *tt.B
	c.N = 1
	var m *MyB
	m.N = 1
	var v testing.B
	v.N = 1
	p := &b
	(*p).N = 1
	var h holder
	h.b.N = 1
	var s S
	s.N = 1
	s.B.N = 1
	n := 0
	n = b.N
	_ = n
}

func generic[T interface{ *testing.B }](b T) {
	_ = b
}
