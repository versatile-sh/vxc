package m

func inTest(xs []int) []int {
	for i := range xs {
		xs = append(xs[:i], xs[i+1:]...)
	}
	return xs
}
