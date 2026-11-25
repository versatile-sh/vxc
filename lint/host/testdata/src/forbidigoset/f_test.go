package forbidigoset

import "fmt"

var X = 1

func Example() {
	fmt.Println("e") // want "use of `fmt.Println` forbidden because \"no prints\""
}
