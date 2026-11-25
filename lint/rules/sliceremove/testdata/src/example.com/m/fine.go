package m

import "slices"

func first(xs []int, bad int) []int {
	for i, x := range xs {
		if x == bad {
			xs = append(xs[:i], xs[i+1:]...)
			break
		}
	}
	return xs
}

func firstReturn(xs []int, bad int) []int {
	for i, x := range xs {
		if x == bad {
			xs = slices.Delete(xs, i, i+1)
			return xs
		}
	}
	return xs
}

func perIteration(paths [][]string) {
	for _, p := range paths {
		parts := slices.Clone(p)
		parts = append(parts[:1], parts[2:]...)
		_ = parts
	}
}

func filtered(groups map[string][]int) {
	for k, g := range groups {
		g = slices.DeleteFunc(g, func(x int) bool { return x < 0 })
		groups[k] = g
	}
}

func once(xs []int, i int) []int {
	return append(xs[:i], xs[i+1:]...)
}

func appendMore(xs, ys []int) []int {
	for range 3 {
		xs = append(xs[:1], ys...)
	}
	return xs
}

func later(xs []int) {
	for i := range xs {
		go func() {
			xs = append(xs[:i], xs[i+1:]...)
		}()
	}
}

func shadowed(xs []int) []int {
	append := func(a []int, b ...int) []int { return a }
	for i := range xs {
		xs = append(xs[:i], xs[i+1:]...)
	}
	return xs
}
