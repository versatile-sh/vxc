package shapes

import (
	"sort"
	s "sort"
)

type byLen []string

func (b byLen) Len() int           { return len(b) }
func (b byLen) Less(i, j int) bool { return len(b[i]) < len(b[j]) }
func (b byLen) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

type ints = sort.IntSlice

type holder struct{ data sort.Interface }

func wrap(xs []int) sort.Interface { return sort.IntSlice(xs) }

func plain(a []int, b []float64, c []string) {
	sort.Sort(sort.IntSlice(a))
	sort.Sort(sort.Float64Slice(b))
	sort.Sort(sort.StringSlice(c))
	s.Sort(s.IntSlice(a))
	(sort.Sort)(sort.IntSlice(a))
	sort.Stable(sort.IntSlice(a))
	sort.Sort(sort.Reverse(sort.IntSlice(a)))
}

func mixed(a []int, c []string) {
	sort.Sort(sort.IntSlice(a))
	sort.Sort(byLen(c))
}

func parenthesized(a []int) {
	sort.Sort((sort.IntSlice(a)))
}

func parenthesizedType(a []int) {
	sort.Sort((sort.IntSlice)(a))
}

func throughAlias(a []int) {
	sort.Sort(ints(a))
}

func throughValue(a []int, h holder) {
	sort.Sort(sort.IntSlice(a))
	sort.Sort(h.data)
}

func throughCall(a []int) {
	sort.Sort(sort.IntSlice(a))
	sort.Sort(wrap(a))
}

func outerClean(a []int, c []string) {
	sort.Sort(sort.IntSlice(a))
	func() {
		sort.Sort(byLen(c))
	}()
}

func innerClean(a []int, c []string) {
	sort.Sort(byLen(c))
	func() {
		sort.Sort(sort.IntSlice(a))
		func() {
			sort.Sort(sort.StringSlice(c))
		}()
	}()
}

func nested(a []int, c []string) {
	func() {
		sort.Sort(sort.IntSlice(a))
		func() {
			sort.Sort(byLen(c))
		}()
	}()
	func() {
		sort.Sort(sort.StringSlice(c))
	}()
}

var global = func(a []int) {
	sort.Sort(sort.IntSlice(a))
}

func (h holder) method(a []int) {
	sort.Sort(sort.IntSlice(a))
	defer sort.Sort(sort.IntSlice(a))
	go sort.Sort(sort.IntSlice(a))
}

func generic[T ~[]int](a T) {
	sort.Sort(sort.IntSlice(a))
}
