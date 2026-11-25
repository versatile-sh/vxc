package foo_test

func footestpkgUnused(a, b int) int { //@ diag("footestpkgUnused - b is unused")
	return a + 123
}
