package flow

import (
	"errors"
	"strconv"

	"example.com/exit"
)

func get() (int, error) { return 0, errors.New("x") }

func noReturn(c bool) int {
	x := 1
	if c {
		x = 2
		exit.Die("stop")
	}
	return x
}

func afterNoReturn() {
	v, err := get()
	if err != nil {
		exit.Die("%v", err)
	}
	v, err = get()
	_ = v
}

func loops() []func() int {
	var fs []func() int
	for i := 0; i < 3; i++ {
		x := i
		x = i * 2
		fs = append(fs, func() int { return x + i })
	}
	for _, s := range []string{"1"} {
		n, err := strconv.Atoi(s)
		n = 3
		_, _ = n, err
	}
	return fs
}

func closures() func() int {
	y := 1
	f := func() int {
		z := y
		z = 4
		return z
	}
	y = 2
	return f
}

func incs() {
	i := 0
	i++
	j := 0
	j += 2
	k := []string(nil)
	_ = k
}

func switches(s string) {
	t := s + "x"
	switch t {
	}
	u := s
	u = s + "y"
	switch {
	case u == "":
	}
}

type Pair[K comparable, V any] struct {
	k K
	v V
}

func Generic[K comparable, V any](m map[K]V, k K) V {
	v, ok := m[k]
	v, ok = m[k], true
	_ = ok
	p := Pair[K, V]{k: k, v: v}
	p = Pair[K, V]{}
	return p.v
}

func Example() {
	x := 1
	x = 2
	_ = x
}

func multi() {
	a, b := 1, 2
	a, b = 3, 4
	_, _ = a, b
	ch := make(chan int)
	r, ok := <-ch
	_ = ok
	r = 1
	_ = r
}
