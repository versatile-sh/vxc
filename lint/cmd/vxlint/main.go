// Command vxlint is the vxc linter: vxlint [flags] [dir].
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/migrate"
)

func main() {
	debug.SetGCPercent(400)
	err := app.Lint(os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil:
	case errors.Is(err, app.ErrFindings), errors.Is(err, migrate.ErrNothing):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
