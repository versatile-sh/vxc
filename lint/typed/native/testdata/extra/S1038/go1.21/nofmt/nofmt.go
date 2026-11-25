package nofmt

import (
	"log"
	"testing"
)

func Sprintf(string, ...any) string { return "" }

func Print(...any) {}

func none(t *testing.T, l *log.Logger) {
	Print(Sprintf("%d", 1))
	t.Error(Sprintf("%d", 1))
	l.Print(Sprintf("%d", 1))
	log.Print(Sprintf("%d", 1))
}
