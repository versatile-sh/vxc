package use

import (
	"fmt"
	"time"

	"example.com/lib"
)

func own(a int) int { return a * 2 }

func discarded(p lib.Point, pp *lib.Point) {
	lib.Add(1, 2)
	lib.Upper("x")
	p.Sum()
	pp.Ptr()
	lib.Make(1)
	lib.Recursive(3)
	lib.Generic(1, 2)
	lib.Slice()
	lib.Index(1)
	lib.Impure(1)
	lib.Panics(1)
	lib.Stub()
	lib.NoResults(1)
	lib.Local(1)
	own(1)
	fmt.Sprintf("%d", 1)
	time.Now()
	f := func(a int) int { return a }
	f(1)
	_ = lib.Add(1, 2)
}

func selfAssign(xs []int, m map[int]int, p lib.Point) {
	xs[lib.Add(1, 2)] = xs[lib.Add(1, 2)]
	xs[lib.Impure(1)] = xs[lib.Impure(1)]
	m[own(1)] = m[own(1)]
	p.X = p.X
	xs[len(xs)-1] = xs[len(xs)-1]
	xs[lib.Index(0)] = xs[lib.Index(0)]
	xs[(lib.Add(1, 2))] = xs[lib.Add(1, 2)]
	p, xs = p, xs
}

func loops(xs []int, ys [][]int) []int {
	var out []int
	for i := range lib.Slice() {
		out = append(out, lib.Slice()[i])
	}
	for i := range xs {
		ys[lib.Add(0, 0)] = append(ys[lib.Add(0, 0)], xs[i])
	}
	for i := range xs {
		ys[lib.Impure(0)] = append(ys[lib.Impure(0)], xs[i])
	}
	for _, x := range xs {
		out = append(out, x)
	}
	for i := range xs {
		v := xs[i]
		out = append(out, v)
	}
	for i := range xs {
		(out) = append(out, (xs[i]))
	}
	for i := range xs {
	label:
		out = append(out, xs[i])
		_ = 0
		goto label
	}
	for i := range xs {
		{
			out = append(out, xs[i])
		}
	}
	return out
}
