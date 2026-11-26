package testableexamples

import "fmt"

func ExampleNoOutput() { // want `missing output for example, go test can't validate it`
	fmt.Println("x")
}

func ExampleWithOutput() {
	fmt.Println("x")
	// Output: x
}

func ExampleEmptyOutput() {
	// Output:
}
