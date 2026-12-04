package appends

func closure() {
	var s []int
	f := func() {
		s = append(s, 1)
	}
	f()
	go func() {
		var t []int
		t = append(t, 2)
	}()
}

func generic[T any](v T) {
	var s []T
	s = append(s, v)
	u := make([]T, 0, 1)
	u = append(u, v)
	w := append(u[:0], v)
	_ = w
}

func use() { generic(1) }

func phis(c bool) {
	var s []int
	if c {
		s = make([]int, 1)
	}
	s = append(s, 1)
	for i := 0; i < 3; i++ {
		s = append(s, i)
	}
}

func spread(c bool) []int {
	a := []int{1}
	b := append([]int(nil), a...)
	b = append(b, 2)
	if c {
		return a
	}
	return nil
}

func returned() []int {
	var s []int
	s = append(s, 1)
	return s
}

func stored(p *[]int) {
	var s []int
	s = append(s, 1)
	*p = s[:0]
}

type T[E any] struct{ es []E }

func (t *T[E]) add(e E) {
	es := t.es
	es = append(es, e)
}
