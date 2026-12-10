//go:build !(js && wasm)

package main

import (
	"context"
	"fmt"
	"os"
)

func serve(context.Context) {
	fmt.Fprintln(os.Stderr, "vxplay targets GOOS=js GOARCH=wasm")
	os.Exit(2)
}
