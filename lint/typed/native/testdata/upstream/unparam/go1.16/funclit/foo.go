package foo

var DoWork func()

func parent() {
	oneUnused := func(f int) { //@ diag("parent$1 - f is unused")
		DoWork()
	}
	oneUnused(3)
}
