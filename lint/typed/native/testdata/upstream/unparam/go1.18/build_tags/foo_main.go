//go:build !other
// +build !other

package foo

func oneUnusedMain(a, b int) int { //@ diag("oneUnusedMain - b is unused")
	return a + 2
}

func multipleImpls(f int) int32 {
	DoWork()
	return 3
}

func (f FooType) multImplsMethod(f2 int) uint32 {
	DoWork()
	return 3
}

func (f *FooType) multImplsMethod2(f3 int) int64 {
	DoWork()
	return 3
}

func multImplsMethod(f int) uint64 { //@ diag("multImplsMethod - f is unused")
	DoWork()
	return 3
}
