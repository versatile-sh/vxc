package a

import (
	"errors"
	"fmt"
)

func init() {}

func A() error {
	fmt.Printf("%d\n", "x")
	return errors.New("Bad thing.")
}
