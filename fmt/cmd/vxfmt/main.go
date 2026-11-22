// Command vxfmt is the vxc formatter: gofmt, gofumpt, goimports and gci in one pass. Usage: vxfmt [flags] [path ...].
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/versatile-sh/vxc/fmt/app"
	"github.com/versatile-sh/vxc/fmt/migrate"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxfmt", moduleVersion())
		return
	}
	debug.SetGCPercent(400)
	err := app.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv)
	switch {
	case err == nil:
	case errors.Is(err, app.ErrChanged), errors.Is(err, migrate.ErrNothing):
		os.Exit(1)
	case errors.Is(err, app.ErrFailed):
		os.Exit(2)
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
