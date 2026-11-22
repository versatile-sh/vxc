// Command vxlint is the syntax-only vxc linter: it links no typed engine and runs typed analyzers in vxlint-typed.
package main

import (
	"os"

	"github.com/versatile-sh/vxc/lint/app"
)

func main() {
	os.Exit(app.Tool{}.Main("vxlint", os.Args[1:], os.Stdout, os.Stderr))
}
