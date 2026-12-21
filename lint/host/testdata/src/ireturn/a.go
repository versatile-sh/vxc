package a

import "fmt"

type I interface{ M() }

type S struct{}

func (S) M() {}

func A() I { return nil } // want `A returns interface`

func B() error { return nil }

func C() any { return nil }

func D() (fmt.Stringer, error) { return nil, nil }

func E[T any]() T { // want `E returns generic interface \(T\)`
	var z T
	return z
}

func F() *S { return nil }

func G() interface{ X() } { return nil }

func H() interface{} { return nil }

func J[T fmt.Stringer]() T { // want `J returns generic interface \(T\) of type param String\(\) string`
	var z T
	return z
}

//nolint:ireturn
func K() I { return nil } // want `K returns interface`
