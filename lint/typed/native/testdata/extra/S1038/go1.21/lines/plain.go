package lines

import (
	"fmt"
	"log"
)

func plain() {
	fmt.Print(fmt.Sprintf("%d", 1))
//line generated.go:100
	fmt.Print(fmt.Sprintf("%d", 2))
	log.Print(fmt.Sprintf("%d", 2))
//line grammar.y:200
	fmt.Print(fmt.Sprintf("%d", 3))
//line /abs/generated.go:300
	fmt.Print(fmt.Sprintf("%d", 4))
}
