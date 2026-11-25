package shapes

type T struct{ f int }

func addresses(x int, t T, p *T, s []int) {
	_ = &x == nil
	_ = &x != nil
	_ = (&x) == (nil)
	_ = (&x) != (nil)
	_ = nil == &x
	_ = &t.f == nil
	_ = &p.f != nil
	_ = &s[0] == nil
	_ = &T{} == nil
	_ = &x == nil && true
	_ = !(&x == nil)
	_ = p == nil
	_ = &x == (*int)(nil)
	var q *int
	_ = &x == q
	_ = *&p == nil
}

func generic[P any](x P) bool {
	return &x == nil
}

func shadowed(x int) bool {
	nil := (*int)(nil)
	return &x == nil
}
