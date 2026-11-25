package foo

var DoWork func()

func reusedRecursively(f int, b bool) rune { //@ diag("reusedRecursively - f is unused")
	if !b {
		return 0
	}
	return reusedRecursively(f, b)
}

func reusedRecursivelySwapped(f1, f2 int, b bool) rune {
	if !b {
		return 0
	}
	return reusedRecursivelySwapped(f2, f1, b)
}

func reusedRecursivelyModified(f int, b bool) rune {
	if !b {
		return 0
	}
	return reusedRecursivelyModified(f+int(1), b)
}

func unusedVariadic(a int, bs ...byte) { //@ diag("unusedVariadic - bs is unused")
	DoWork()
	println(a)
}

func reusedRecursivelyVariadic(a int, bs ...byte) { //@ diag("reusedRecursivelyVariadic - bs is unused")
	if a == 0 {
		reusedRecursivelyVariadic(a, bs...)
	}
}
