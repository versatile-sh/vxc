package forbidigo

import "fmt"

func F() {
	fmt.Println("a") // want "use of `fmt.Println` forbidden by pattern `\\^\\(fmt\\\\.Print\\(\\|f\\|ln\\)\\|print\\|println\\)\\$`"
	println("b")     // want "use of `println` forbidden by pattern"
	fmt.Println("c") //permit:fmt.Println // want "use of `fmt.Println` forbidden"
}
