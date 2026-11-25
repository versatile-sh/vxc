package foo

import (
	"errors"
	"log"
	"net/http"
)

func dummyImpl(f int) {}

func panicImpl(f int) { panic("dummy") }

func nonPanicImpl(w http.ResponseWriter, f int) { //@ diag("nonPanicImpl - f is unused")
	for i := 0; i < 10; i++ {
		w.Write([]byte("foo"))
	}
	panic("default")
}

func throw(v ...interface{}) {}

func throwImpl(f int) { throw("dummy") }

func endlessLoop(w http.ResponseWriter) {
	for {
		w.Write([]byte("foo"))
	}
}

func nonPanicImpl2(w http.ResponseWriter, f int) { //@ diag("nonPanicImpl2 - f is unused")
	endlessLoop(w)
	panic("unreachable")
}

func zeroImpl(f int) (int, string, []byte) { return 0, "", nil }

func errorsImpl(f int) error { return errors.New("unimpl") }

type fooError int

const constFoo = fooError(123)

func (f fooError) Error() string { return "foo" }

func customErrImpl(f fooError) error { return constFoo }

var iface interface{}

func nonConstImpl(f fooError, s string) error { return iface.(error) } //@ diag("nonConstImpl - f is unused") diag("nonConstImpl - s is unused")

func logImpl(f int) { log.Print("not implemented") }

func oneOverwritten(a int, i uint8) (int, uint8) { //@ diag("oneOverwritten - i is unused")
	i = 3
	a += 1
	return a, i
}

type fooStruct struct {
	field string
}

func zeroStructImpl(f fooStruct) fooStruct {
	return fooStruct{}
}

func zeroMapImpl(f int) map[int]int {
	return map[int]int{}
}

func zeroMapMakeImpl(f int) map[int]int {
	return make(map[int]int, 0)
}

func customError(msg string) error { return errors.New("custom: " + msg) }
func customErrorImpl(f fooError) (int8, error) {
	return -1, customError("x: bar")
}

func customErrorf(msg string) error { return errors.New("custom: " + msg) }
func customErrorfImpl(f fooError) (int8, error) {
	return -1, customErrorf("x: bar")
}
