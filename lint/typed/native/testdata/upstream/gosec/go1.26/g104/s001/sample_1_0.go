package main

import (
	"fmt"
	"io/ioutil"
	"os"
)

func a() error {
	return fmt.Errorf("This is an error")
}

func b() {
	fmt.Println("b")
	ioutil.WriteFile("foo.txt", []byte("bar"), os.ModeExclusive) //@ diag("G104: Errors unhandled"), diag("G306: Expect WriteFile permissions to be 0600 or less")
}

func c() string {
	return fmt.Sprintf("This isn't anything")
}

func main() {
	_ = a()
	a() //@ diag("G104: Errors unhandled")
	b()
	c()
}
