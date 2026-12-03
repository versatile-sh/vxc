package lib

import "strings"

func Add(a, b int) int { return a + b }

func Upper(s string) string { return strings.ToUpper(s) }

type Point struct{ X, Y int }

func (p Point) Sum() int { return p.X + p.Y }

func (p *Point) Ptr() int { return p.X }

func Make(x int) Point { return Point{x, x} }

func Recursive(n int) int {
	if n == 0 {
		return 0
	}
	return Recursive(n - 1)
}

func Generic[T ~int](a, b T) T { return a + b }

func Slice() []int { return nil }

func Index(i int) int { return []int{1, 2, 3}[i] }

var counter int

func Impure(n int) int {
	counter++
	return n
}

func Panics(n int) int {
	if n < 0 {
		panic("negative")
	}
	return n
}

func Stub() int { panic("not implemented") }

func NoResults(n int) {}

func Local(n int) int {
	x := n
	p := &x
	return *p
}
