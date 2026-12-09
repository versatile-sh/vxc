//go:build !(js && wasm)

package main

import (
	"fmt"
	"os"
)

func serve() {
	fmt.Fprintln(os.Stderr, "vxplay targets GOOS=js GOARCH=wasm")
	os.Exit(2)
}
