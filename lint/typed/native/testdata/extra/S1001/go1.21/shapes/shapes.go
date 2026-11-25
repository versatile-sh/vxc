package shapes

type T struct{ s []int }

type Ints []int

func src() []int { return nil }

func copies(dst, srcs []int, a, b [4]int, pa, pb *[4]int, c [3]int, t T, u Ints, bs []byte, s string, fs []float64, m map[int]int) {
	for i, x := range srcs {
		dst[i] = x
	}
	for i := range srcs {
		dst[i] = srcs[i]
	}
	for i := 0; i < len(srcs); i++ {
		dst[i] = srcs[i]
	}
	for i, x := range srcs {
		(dst)[(i)] = (x)
	}
	for i := range srcs {
		(dst[i]) = (srcs)[i]
	}
	for i := 0x0; i < len(srcs); i++ {
		dst[i] = srcs[i]
	}
	for i := +0; (i) < (len)((srcs)); (i)++ {
		dst[i] = srcs[i]
	}
	for i := 0; i < len(srcs); i++ {
		{
			dst[i] = srcs[i]
		}
	}
	for i, x := range a {
		b[i] = x
	}
	for i := range pa {
		pb[i] = pa[i]
	}
	for i, x := range pa {
		b[i] = x
	}
	for i, x := range a {
		dst[i] = x
	}
	for i, x := range srcs {
		a[i] = x
	}
	for i, x := range c {
		a[i] = x
	}
	for i, x := range t.s {
		dst[i] = x
	}
	for i, x := range srcs {
		t.s[i] = x
	}
	for i, x := range u {
		dst[i] = x
	}
	for i, x := range srcs {
		u[i] = x
	}
	for i, x := range s {
		bs[i] = byte(x)
	}
	for i, x := range fs {
		dst[i] = int(x)
	}
	for i, x := range m {
		dst[i] = x
	}
	for i, x := range src() {
		dst[i] = x
	}
	for i := range src() {
		dst[i] = src()[i]
	}
	for i, x := range srcs {
		srcs[i] = x
	}
	for i, x := range srcs {
		dst[i+0] = x
	}
	for i, x := range srcs {
		dst[i] = x + 0
	}
	for i, x := range srcs {
		dst[i] = x
		println()
	}
	var i, x int
	for i, x = range srcs {
		dst[i] = x
	}
	for i := 1; i < len(srcs); i++ {
		dst[i] = srcs[i]
	}
	for i := 0; i <= len(srcs); i++ {
		dst[i] = srcs[i]
	}
	for i := 0; i < len(srcs); i += 1 {
		dst[i] = srcs[i]
	}
	for i := 0; i < len(dst); i++ {
		dst[i] = srcs[i]
	}
	for j := 0; j < len(srcs); j++ {
		dst[j] = srcs[j]
	}
	nested := [][]int{dst}
	for i, x := range srcs {
		nested[i][i] = x
	}
	for i, x := range srcs {
		nested[0][i] = x
	}
	for i := range srcs {
		dst[i] = srcs[i]
	}
	for i := 0; i < len(srcs); i++ {
		dst[i] = srcs[i]
	}
}

func generic[E any, S ~[]E](dst, src S) {
	for i, x := range src {
		dst[i] = x
	}
}

func arrays(dst *[4]int, src [4]int) {
	for i := range dst {
		dst[i] = src[i]
	}
}
