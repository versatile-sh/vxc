package shapes

import (
	"sort"
)

type sl []int

type ar [3]int

func shapes(a ar, p *[]int, i any, s sl, m map[int]int) {
	sort.Slice(nil, nil)
	sort.Slice(a, nil)
	sort.Slice(&a, nil)
	sort.Slice(p, nil)
	sort.Slice(i, nil)
	sort.Slice(s, nil)
	sort.Slice(m, nil)
	sort.Slice(3, nil)
	sort.SliceStable("x", nil)
	sort.SliceIsSorted(a, nil)
	sort.SliceIsSorted(any(nil), nil)
	defer sort.Slice(m, nil)
	go sort.SliceStable(a, nil)
	func() {
		sort.Slice(m, nil)
	}()
	var e error
	sort.Slice(e, nil)
}

func generic[S ~[]int](s S, m map[int]int) {
	sort.Slice(s, nil)
	sort.Slice(m, nil)
}
