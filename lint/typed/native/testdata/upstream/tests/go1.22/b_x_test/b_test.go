package b_x_test

import (
	"example.com/a"
	"example.com/b"
)

func ExampleFoo_F() {
	var x b.Foo
	x.F()
	a.Foo()
}

func ExampleFoo_G() { //@ diag(re"ExampleFoo_G refers to unknown field or method: Foo.G")

}

func ExampleBar_F() { //@ diag(re"ExampleBar_F refers to unknown identifier: Bar")

}
