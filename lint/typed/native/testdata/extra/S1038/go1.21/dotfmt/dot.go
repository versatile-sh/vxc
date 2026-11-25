package dotfmt

import (
	. "fmt"
	"log"
	"testing"
)

func dotted(t *testing.T, l *log.Logger) {
	Print(Sprintf("%d", 1))
	Println(Sprintf("%d", 1))
	Println((Sprintf)(("%d"), 1))
	(Print)(Sprintf("%d", 1))
	_ = Sprint(Sprintf("%d", 1))
	_ = Sprintln(Sprintf("x"))
	t.Error(Sprintf("%d", 1))
	l.Print(Sprintf("%d", 1))
	log.Default().Fatal(Sprintf("%d", 1))
	log.Panicln((Sprintf)("%d", 1))
}
