package flow

import "example.com/exit"

type T struct {
	F func()
	n int
}

func (T) M() {}

func noReturnElsewhere(c bool) {
	var s []int
	if c {
		s = make([]int, 1)
	} else {
		exit.Die("no")
	}
	if s == nil {
	}
}

func noReturnMethod(c bool, l *exit.Logger) {
	var m map[string]int
	if c {
		m = map[string]int{}
	} else {
		l.Fatal("no")
	}
	if m != nil {
	}
}

func parens() {
	p := new(int)
	if (p) == nil {
	}
	if p != (nil) {
	}
	if q := (p); q == nil {
	}
}

func shadowedNil() {
	nil := new(int)
	p := new(int)
	if p == nil {
	}
}

func closures() {
	f := func() {}
	if f == nil {
	}
	g := func() {
		q := make(chan int)
		if q != nil {
		}
	}
	g()
	var t T
	if t.M == nil {
	}
	if T.M != nil {
	}
	if (*T).M != nil {
	}
	if noReturnElsewhere == nil {
	}
	go func() {
		x := new(T)
		if &x.n != nil {
		}
		if x != nil {
		}
	}()
}

func phis(c bool) {
	var a []byte
	if c {
		a = make([]byte, 1)
	} else {
		a = make([]byte, 2)
	}
	if a == nil {
	}
	b := a[:0]
	if b != nil {
	}
	var t T
	ff := &t.n
	if ff == nil {
	}
}

func _() {
	p := new(int)
	if p == nil {
	}
}

var initialized = func() bool {
	p := new(int)
	if p == nil {
		return false
	}
	return true
}()

func notTracked(p *int) {
	if p == nil {
	}
	q := p
	if q != nil {
	}
}
