package main

import (
	"fmt"
	"io/ioutil"
	"os"
)

func a() {
	fmt.Println("a")
	ioutil.WriteFile("foo.txt", []byte("bar"), os.ModeExclusive) //@ diag("G104: Errors unhandled"), diag("G306: Expect WriteFile permissions to be 0600 or less")
}

func main() {
	a()
}
