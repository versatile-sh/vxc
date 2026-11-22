// Command gvlint is the go-versatile linter: gvlint [flags] [dir].
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/versatile-sh/go-versatile/app"
)

func main() {
	err := app.Lint(os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil:
	case errors.Is(err, app.ErrFindings):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
