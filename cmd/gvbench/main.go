// Command gvbench is the go-versatile developer tool: the benchmark runner and the probes.
package main

import (
	"fmt"
	"os"

	"github.com/versatile-sh/go-versatile/app"
)

func main() {
	if err := app.Bench(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
