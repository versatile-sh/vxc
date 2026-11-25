package dotlog

import (
	"fmt"
	. "log"
)

func dotted(l *Logger) {
	Print(fmt.Sprintf("%d", 1))
	Println(fmt.Sprintf("%d", 1))
	Fatal(fmt.Sprintf("%d", 1))
	Fatalln(fmt.Sprintf("%d", 1))
	Panic(fmt.Sprintf("%d", 1))
	Panicln((fmt.Sprintf)("%d", 1))
	(Print)(fmt.Sprintf("%d", 1))
	Printf(fmt.Sprintf("%d", 1))
	l.Print(fmt.Sprintf("%d", 1))
	Default().Fatal(fmt.Sprintf("%d", 1))
}
