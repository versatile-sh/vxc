package nlreturn

func F(a int) int {
	x := a + 1
	return x // want "return with no blank line before"
}

func G(a int) int {
	return a
}
