// Command vxlint is the syntax-only vxc linter: it links no typed engine and runs typed analyzers in vxlint-typed.
package main

import (
	"os"

	"github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/lint/app"
)

func main() {
	stop := debug.Begin(os.Environ(), os.Stderr)
	code := app.Tool{}.Main("vxlint", os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
