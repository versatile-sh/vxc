// Command gvl is the go-versatile-lint command line: lint, probe and bench.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/versatile-sh/go-versatile-lint/app"
)

func main() {
	err := app.Run(os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil:
	case errors.Is(err, app.ErrFindings):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
