package p

import "fmt"

// Quiet formats without printing.
func Quiet() error {
	return fmt.Errorf("x")
}
