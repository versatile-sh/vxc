package shapes

import "example.com/other"

type A struct {
	X int
	Y string
}

type B struct {
	X int
	Y string
}

type Tagged struct {
	X int    `json:"x"`
	Y string `json:"y"`
}

type C struct {
	X int
}

type D struct {
	Y string
	X int
}

type AliasB = B

type Q struct {
	A int
	B string
}

type Holder struct{ b B }

func converts(b B, t Tagged, c C, d D, p other.P, h Holder, ab AliasB, pb *B) {
	_ = A{X: b.X, Y: b.Y}
	_ = A{b.X, b.Y}
	_ = A{Y: b.Y, X: b.X}
	_ = A{X: t.X, Y: t.Y}
	_ = A{X: b.X}
	_ = &A{X: b.X, Y: b.Y}
	_ = &(A{X: b.X, Y: b.Y})
	_ = A{X: b.X, Y: t.Y}
	_ = A{X: (b).X, Y: b.Y}
	_ = A{X: (b.X), Y: b.Y}
	_ = A{X: h.b.X, Y: h.b.Y}
	_ = A{X: ab.X, Y: ab.Y}
	_ = AliasB{X: b.X, Y: b.Y}
	_ = B{X: b.X, Y: b.Y}
	_ = A{X: pb.X, Y: pb.Y}
	_ = Q{A: p.A, B: p.B}
	_ = C{X: b.X}
	_ = A{}
	_ = []A{{X: b.X, Y: b.Y}}
	_ = map[string]A{"k": {X: b.X, Y: b.Y}}
	_ = A{X: d.X, Y: d.Y}
	_ = A{
		X: b.X,
		Y: b.Y,
	}
}

type G[T any] struct {
	V T
}

type H[T any] struct {
	V T
}

func generic(g G[int]) H[int] {
	return H[int]{V: g.V}
}
