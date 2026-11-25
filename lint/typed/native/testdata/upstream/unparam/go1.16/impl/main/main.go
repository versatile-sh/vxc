package main

import "flag"

func oneUnused(a, b int) int { //@ diag("oneUnused - b is unused")
	return a + 123
}

var DoWork func()

type flagFunc func(string)

func (f flagFunc) Set(s string) error {
	DoWork()
	f(s)
	return nil
}

func (f flagFunc) String() string { return "" }

func init() {
	someFunc := func(s string) {
		DoWork()
		println(s)
	}
	flag.Var(flagFunc(someFunc), "someflag", "")
}
