package a

import "math"

type local []string

type generic[T any] []T

var pkg = make([]int, 3)

func Multiple() []int {
	x, y := make([]int, math.MaxInt8), make([]int, math.MaxInt8)
	return append(x, append(y, 1)...)
}

func Shadowed() []int {
	x := make([]int, 2)
	{
		x := []int{}
		x = append(x, 1)
		_ = x
	}
	return append(x, 2)
}

func Reassigned() []int {
	var x []int
	x = make([]int, 4)
	return append(x, 1)
}

func ZeroLength() []int {
	x := make([]int, 0)
	y := make([]int, 0, 8)
	z := make([]int, 1, 8)
	return append(append(x, y...), append(z, 1)...)
}

func Suppressed() []int {
	x := make([]int, 3)
	return append(x, 1) // nozero
}

func Types() {
	l := make(local, 3)
	l = append(l, "a")
	o := make(other, 3)
	o = append(o, 1)
	g := make(generic[int], 2)
	g = append(g, 1)
	m := make(map[string]int, 3)
	c := make(chan int, 3)
	_, _, _, _, _ = l, o, g, m, c
}

func Fields() {
	var s struct{ f []int }
	s.f = make([]int, 3)
	s.f = append(s.f, 1)
}

func Package() []int {
	pkg = make([]int, 2)
	return append(pkg, 1)
}

func Closure() func() []int {
	x := make([]int, 5)
	return func() []int {
		return append(x, 1)
	}
}

func ValueSpec() []int {
	var x = make([]int, 3)
	return append(x, 1)
}

func Parameter(x []int) []int {
	x = make([]int, len(x))
	return append(x, 1)
}
