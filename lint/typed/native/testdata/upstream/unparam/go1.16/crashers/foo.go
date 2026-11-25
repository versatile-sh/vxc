package foo

func oneUnused(a, b int) int { //@ diag("oneUnused - b is unused")
	return a + 123
}

type RecursiveIface interface {
	Foo(RecursiveIface)
}

var _ = 3
