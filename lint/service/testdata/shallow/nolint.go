package p

import "fmt"

// Quiet silences some calls inside its body.
func Quiet() {
	//nolint:forbidigo
	fmt.Println("a")
	fmt.Println("b") //nolint:forbidigo
	fmt.Println("c")
}
