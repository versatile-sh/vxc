// Package lib has embedded fields reached from another package.
package lib

type Inner struct {
	F     int
	inner int
}

func (Inner) Get() Outer { return Outer{} }

type Outer struct {
	Inner
	G int
}

type Hidden struct {
	unexported
	H int
}

type unexported struct{ U int }

var Var Outer

var Ptr = &Outer{}

func New() Outer { return Outer{} }
