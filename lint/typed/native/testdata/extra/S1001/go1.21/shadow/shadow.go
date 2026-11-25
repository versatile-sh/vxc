package shadow

func copy() {}

func loops(dst, src []int, a, b [2]int) {
	for i, x := range src {
		dst[i] = x
	}
	for i, x := range a {
		b[i] = x
	}
	copy()
}

func lengths(dst, src []int) {
	len := func([]int) int { return 0 }
	for i := 0; i < len(src); i++ {
		dst[i] = src[i]
	}
}

func local(dst, src []int) {
	copy := 1
	_ = copy
	for i, x := range src {
		dst[i] = x
	}
}
