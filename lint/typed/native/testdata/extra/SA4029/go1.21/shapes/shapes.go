package shapes

import (
	"sort"
	srt "sort"
)

type ints = sort.IntSlice

type Ints = sort.IntSlice

type mine sort.IntSlice

type holder struct{ xs []int }

func sorts(xs []int, fs []float64, ss []string, h holder, named sort.IntSlice) {
	xs = sort.IntSlice(xs)
	fs = sort.Float64Slice(fs)
	ss = sort.StringSlice(ss)
	xs = srt.IntSlice(xs)
	xs = (sort.IntSlice)(xs)
	xs = sort.IntSlice((xs))
	(xs) = sort.IntSlice(xs)
	xs = ints(xs)
	xs = mine(xs)
	h.xs = sort.IntSlice(h.xs)
	named = sort.IntSlice(named)
	{
		xs := sort.IntSlice(xs)
		_ = xs
	}
	var ys []int
	ys = sort.IntSlice(xs)
	type local = sort.IntSlice
	xs = local(xs)
	_, _ = ys, xs
}
