package use

import (
	"errors"
	"os"

	"example.com/lib"
)

type local struct{}

func (local) Error() string { return "" }

func ownTyped() error {
	var p *local
	return p
}

func compare(t lib.T, pt *lib.T) {
	if lib.Typed() == nil {
	}
	if lib.Concrete(true) != nil {
	}
	if lib.Never() == nil {
	}
	if lib.Untyped(false) == nil {
	}
	if _, err := lib.Multi(); err != nil {
	}
	if lib.FromGlobal() == nil {
	}
	if lib.Generic(1) == nil {
	}
	if lib.Generic[string]("x") != nil {
	}
	if t.Method() == nil {
	}
	if _, err := pt.Pointer(); err == nil {
	}
	if a, _ := pt.Pointer(); a == nil {
	}
	if lib.Recursive(3) == nil {
	}
	if lib.Even(4) == nil || lib.Odd(3) != nil {
	}
	if lib.Closure() == nil {
	}
	if lib.Wrapped() == nil {
	}
	if lib.Trivial() == nil {
	}
	if lib.Iface() == nil {
	}
	if ownTyped() == nil {
	}
	if errors.New("x") == nil {
	}
	if _, err := os.Open("x"); err == nil {
	}
	method := t.Method
	if method() == nil {
	}
	f := func() error { return lib.Typed() }
	if f() == nil {
	}
	var e error = &local{}
	if e == nil {
	}
	if lib.Slice() == nil || lib.Map() == nil {
	}
}

func generic[T error](v T) {
	var e error = v
	if e == nil {
	}
}
