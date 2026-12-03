package lib

import "errors"

type E struct{ msg string }

func (e *E) Error() string { return e.msg }

var global *E

var Sentinel = errors.New("sentinel")

func Typed() error {
	var p *E
	return p
}

func Concrete(bad bool) error {
	var p *E
	if bad {
		p = &E{"bad"}
	}
	return p
}

func Never() error { return &E{"never"} }

func Untyped(bad bool) error {
	if bad {
		return &E{"bad"}
	}
	return nil
}

func Multi() (int, error) {
	var p *E
	return 1, p
}

func FromGlobal() error { return global }

func Generic[T any](v T) error {
	var p *E
	_ = v
	return p
}

type T struct{}

func (T) Method() error {
	var p *E
	return p
}

func (*T) Pointer() (error, error) {
	var p *E
	return nil, p
}

func Recursive(n int) error {
	if n == 0 {
		var p *E
		return p
	}
	return Recursive(n - 1)
}

func Even(n int) error {
	if n == 0 {
		var p *E
		return p
	}
	return Odd(n - 1)
}

func Odd(n int) error {
	if n == 0 {
		var p *E
		return p
	}
	return Even(n - 1)
}

func Closure() error {
	f := func() *E { return nil }
	return f()
}

func Wrapped() error { return Typed() }

func Trivial() error { panic("not implemented") }

func Slice() []int { return []int{1} }

func Map() map[string]int { return nil }

func Iface() any {
	var p *E
	return p
}
