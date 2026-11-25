package dot

import (
	. "fmt"
	"log"
)

func dotted(l *log.Logger, b []byte) {
	Print(b)
	Println("x", b)
	_ = Sprint(b)
	(Print)(b)
	Printf("%s", b)
}
