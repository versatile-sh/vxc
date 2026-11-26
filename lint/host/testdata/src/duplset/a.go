package duplset

func A(xs []int) int { // want "3-11 lines are duplicate of `testdata/src/duplset/a.go:13-21`"
	total := 0
	for _, x := range xs {
		if x > 0 {
			total += x
		}
	}
	return total
}

func B(ys []int) int { // want "13-21 lines are duplicate of `testdata/src/duplset/a.go:3-11`"
	sum := 0
	for _, y := range ys {
		if y > 0 {
			sum += y
		}
	}
	return sum
}
