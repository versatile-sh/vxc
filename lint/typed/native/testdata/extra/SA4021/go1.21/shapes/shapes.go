package shapes

func appends(xs []int, ys [][]int) []int {
	xs = append(xs)
	xs = append(xs, 1)
	xs = append(xs, xs...)
	xs = (append)(xs)
	xs = append((xs))
	xs = append(append(xs))
	xs = append(append(xs), 1)
	_ = append(ys[0])
	_ = append([]int{})
	_ = append([]int(nil))
	defer func() { _ = append(xs) }()
	return append(xs)
}

func shadowed(xs []int) []int {
	append := func(xs []int, more ...int) []int { return xs }
	return append(xs)
}

func generic[S ~[]E, E any](s S) S {
	return append(s)
}

var global = append([]int{1})
