package nlreturnone

func F(x int) int {
	y := x
	return y // want "return with no blank line before"
}
