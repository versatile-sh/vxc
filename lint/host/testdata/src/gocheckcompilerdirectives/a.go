package gocheckcompilerdirectives

//go:noinline
func A() {}

//go:nosuch // want "compiler directive unrecognized: //go:nosuch"
func B() {}

// go:noinline
func C() {}
