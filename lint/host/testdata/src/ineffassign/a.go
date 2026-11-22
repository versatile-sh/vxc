package ineffassign

func F() int {
	x := 1 // want "ineffectual assignment to x"
	x = 2  // want "ineffectual assignment to x"
	x = 3
	return x
}
