package gen

type Box[T any] struct {
	v T
	f func(T)
}

func (b *Box[T]) Set(v T) { b.v = v }

func Make[T any]() {
	s := make([]T, 0)
	if s == nil {
	}
	m := make(map[string]T)
	if m != nil {
	}
	b := &Box[T]{}
	if b == nil {
	}
	if b.Set == nil {
	}
	fv := &b.v
	if fv != nil {
	}
	if b.f == nil {
	}
}

func Use() {
	Make[int]()
	Make[string]()
	var b Box[int]
	if b.Set != nil {
	}
	id := Ident[int]
	if id == nil {
	}
}

func Ident[T any](v T) T { return v }
