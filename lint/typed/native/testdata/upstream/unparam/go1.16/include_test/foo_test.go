package foo

func footestUnused(a, b int) int { //@ diag("footestUnused - b is unused")
	return a + 123
}
