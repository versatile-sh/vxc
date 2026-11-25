package foo

func fooUnused(a, b int) int { //@ diag("fooUnused - b is unused")
	return a + 123
}
