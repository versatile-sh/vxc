package dupl

func A(xs []int) int {
	total := 0
	for _, x := range xs {
		if x > 10 {
			total += x * 2
		} else {
			total -= x
		}
	}
	return total
}

func B(xs []int) int {
	total := 0
	for _, x := range xs {
		if x > 10 {
			total += x * 2
		} else {
			total -= x
		}
	}
	return total
}
