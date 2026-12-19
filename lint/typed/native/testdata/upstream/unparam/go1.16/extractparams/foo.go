package foo

var DoWork func()

var Sink interface{}

type FooType int

func funcResultAsParams(a, b FooType) FooType {
	DoWork()
	return a + 1
}

func (f FooType) methodResultAsParams(a, b FooType) FooType {
	DoWork()
	return a + 1
}

func generateResults() (a, b FooType) { return }

func funcResultAsParam(a FooType) { //@ diag("funcResultAsParam - a is unused")
	DoWork()
}

func (f FooType) methodResultAsParam(a FooType) FooType { //@ diag("(FooType).methodResultAsParam - a is unused")
	DoWork()
	return 3
}

func generateResult() (a FooType) { return }

func funcResultsAsParams(a, b FooType) FooType { //@ diag("funcResultsAsParams - b is unused")
	DoWork()
	return a + 1
}

func funcResultNotAsParams(a, b FooType) FooType { //@ diag("funcResultNotAsParams - b is unused")
	DoWork()
	return a + 1
}

func ResultCalls() {
	a, b := generateResults()
	Sink = funcResultNotAsParams(a, b)

	var f FooType
	Sink = funcResultAsParams(1, 2)
	Sink = funcResultAsParams(generateResults())
	Sink = f.methodResultAsParams(1, 2)
	Sink = f.methodResultAsParams(generateResults())
	go funcResultAsParam(4)
	go funcResultAsParam(generateResult())
	Sink = f.methodResultAsParam(4)
	Sink = f.methodResultAsParam(generateResult())
	Sink = funcResultsAsParams(generateResult(), generateResult())
}

func returnResultsOwn() (FooType, FooType) { //@ diag(re`returnResultsOwn - result 0 \(.*FooType\) is never used`)
	a := generateResult()
	a++
	return a, a * 2
}

func returnResultsDirectly() (FooType, FooType) {
	return generateResults()
}

func ReturnResultsCalls() {
	_, Sink = returnResultsOwn()
	_, Sink = returnResultsOwn()
	_, Sink = returnResultsDirectly()
	_, Sink = returnResultsDirectly()
}

func (f FooType) methodValueResultsAsParams(a, b FooType) FooType {
	DoWork()
	return a + 1
}

func MethodValueCalls(f FooType) {
	methodValue := f.methodValueResultsAsParams
	Sink = methodValue(generateResults())
}
