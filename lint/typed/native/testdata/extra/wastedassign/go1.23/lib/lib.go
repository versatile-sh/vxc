package lib

import "example.com/deep"

var Default = 3

type Outer struct {
	deep.Inner
	Name string
}

func Make() Outer { return Outer{} }

func Generic[T comparable](a, b T) bool { return a == b }

func Pair() (int, error) { return deep.Counter, nil }
