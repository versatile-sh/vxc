package main

import (
	"os"
)

func openFromArgs() {
	if len(os.Args) > 1 {
		os.Open(os.Args[1]) //@ diag("G104: Errors unhandled"), diag("G703: Path traversal via taint analysis: os.Open")
	}
}
