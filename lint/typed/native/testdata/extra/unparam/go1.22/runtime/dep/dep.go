package dep

type Box[T any] struct {
	_ [0]*T
	v T
}

func (b *Box[T]) Get() T { return b.v }

type Embed struct{ Inner }

type Inner struct{}

func (Inner) Hello(n int) int { return n }

func Take(v any) {}
