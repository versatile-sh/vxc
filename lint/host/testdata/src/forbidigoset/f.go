package forbidigoset

import (
	"fmt"
	str "strings"
)

func F() {
	fmt.Println("a")     // want "use of `fmt.Println` forbidden because \"no prints\""
	println("b")         // want "use of `println` forbidden because \"builtin print\""
	_ = str.ToUpper("x") // want "use of `str.ToUpper` forbidden by pattern `\\^strings\\\\.ToUpper\\$`"
	_ = str.ToLower("x")
}
