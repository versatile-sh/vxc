package nlreturnset

func F(a int) int {
	x := a
	x++
	x++
	return x // want "return with no blank line before"
}
