package fields

type T struct {
	a, b int
	s    []int
}

func (t T) SetA() { t.a = 1 }

func (t T) ReadAfter() int {
	t.a = 1
	return t.a
}

func (t T) ReadBefore() int {
	x := t.b
	t.b = 2
	return x
}

func (t T) Loop(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += t.a
		t.a = i
	}
	return s
}

func (t T) Escapes() *T {
	t.a = 1
	return &t
}

func (t T) Whole() T {
	t.a = 3
	return t
}

func (t T) Reassigned() {
	t = T{}
	t.a = 1
}

func (t T) Closure() func() int {
	t.a = 1
	return func() int { return t.a }
}

func (t T) Slice() {
	t.s = append(t.s, 1)
}

func (t T) Twice() int {
	t.a = 1
	t.a = 2
	return t.a
}

func (t T) Branch(c bool) int {
	if c {
		t.a = 1
	} else {
		t.b = 2
		return t.b
	}
	return 0
}

type G[X any] struct{ v X }

func (g G[X]) Set(x X) { g.v = x }

type Named T

func (n Named) Set() { n.b = 4 }

type I int

func (i I) Set() { i = 2 }

func (t *T) Pointer() { t.a = 1 }
