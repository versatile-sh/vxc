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
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxlint", moduleVersion())
		return
	}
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

// moduleVersion is the module version recorded at build time: a tag under go install, "(devel)" from a checkout.
func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
