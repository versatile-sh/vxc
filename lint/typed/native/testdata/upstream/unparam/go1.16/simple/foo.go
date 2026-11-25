package foo

var DoWork func()

func allUsed(a, b int) int { return a + b }

func oneUnused(a, b int) int { //@ diag("oneUnused - b is unused")
	return a + 123
}

type fooStruct struct {
	f int
}

func sliceUnused(f []fooStruct) { //@ diag("sliceUnused - f is unused")
	DoWork()
}
