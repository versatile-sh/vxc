package a_test

import _ "example.com/a"

func ExampleFoo() {} // OK because a.Foo exists

func ExampleBar() {} //@ diag(re"ExampleBar refers to unknown identifier: Bar")
