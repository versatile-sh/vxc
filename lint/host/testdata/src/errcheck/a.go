package errcheck

import (
	"fmt"
	"os"
)

type closer struct{}

func (closer) Close() error { return nil }

func F() {
	os.Remove("x") // want "Error return value of `os.Remove` is not checked"
	var c closer
	c.Close() // want "Error return value of `c.Close` is not checked"
	_ = os.Remove("y")
	fmt.Println("excluded by default")
}
