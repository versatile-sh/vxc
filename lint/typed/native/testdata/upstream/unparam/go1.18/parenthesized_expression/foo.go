package foo

var DoWork func()

type FooType int

func (f *(FooType)) multImplsMethod(a int) int64 { //@ diag("(*FooType).multImplsMethod - a is unused")
	DoWork()
	return 3
}

func (f *(FooType)) multImplsMethod2(a int) int64 { //@ diag("(*FooType).multImplsMethod2 - a is unused")
	DoWork()
	return 3
}
