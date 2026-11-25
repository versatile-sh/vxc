package foo

import "net/http"

var DoWork func()

func oneUnused(a, b int) int { //@ diag("oneUnused - b is unused")
	return a + 123
}

func Handler(w http.ResponseWriter, r *http.Request) {
	DoWork()
	w.Write([]byte("hi"))
}

type FooIface interface {
	foo(w http.ResponseWriter, code int) error
}

type FooMayImpl struct{}

func (f *FooMayImpl) foo(w http.ResponseWriter, code int) error {
	DoWork()
	w.Write([]byte("hi"))
	return nil
}

func FooMayUse(f FooIface) {
	f.foo(nil, 0)
}

func FooDoesUse(f FooMayImpl) {
	FooMayUse(&f)
}

type EnsuredIface interface {
	implMethod(a, b string) string
}

var _ EnsuredIface = (*EnsuredImpl)(nil)

type EnsuredImpl struct{}

func (e *EnsuredImpl) implMethod(a, b string) string {
	DoWork()
	return a + "bar"
}

func (e *EnsuredImpl) otherMethod(a, b uint) uint { //@ diag("(*EnsuredImpl).otherMethod - b is unused")
	DoWork()
	return a + 3
}
