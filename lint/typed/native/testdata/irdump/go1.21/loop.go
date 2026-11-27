package p

func captures(xs []int) []func() int {
	var out []func() int
	for i := 0; i < len(xs); i++ {
		out = append(out, func() int { return xs[i] })
	}
	for _, x := range xs {
		out = append(out, func() int { return x })
	}
	return out
}

func minMax(a, b int) (int, int) { return min(a, b), max(a, b) }

func clearIt(m map[string]int, s []int) {
	clear(m)
	clear(s)
}
