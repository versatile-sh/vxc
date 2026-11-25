package copyloopvaralias

func Sum(xs []int) int {
	t := 0
	for _, y := range xs {
		z := y // want `The copy of the 'for' variable "y" can be deleted \(Go 1\.22\+\)`
		t += z
	}
	return t
}
