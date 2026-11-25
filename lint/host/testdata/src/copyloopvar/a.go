package copyloopvar

func Sum(xs []int) int {
	t := 0
	for _, x := range xs {
		x := x // want `The copy of the 'for' variable "x" can be deleted \(Go 1\.22\+\)`
		t += x
	}
	for _, y := range xs {
		z := y
		t += z
	}
	return t
}
