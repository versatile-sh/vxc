package dupl

func A(xs []int) int {
	total := 0
	for _, x := range xs {
		if x > 0 {
			total += x
		}
	}
	return total
}

func B(ys []int) int {
	sum := 0
	for _, y := range ys {
		if y > 0 {
			sum += y
		}
	}
	return sum
}
