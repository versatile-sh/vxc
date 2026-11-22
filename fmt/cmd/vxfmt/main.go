// Command vxfmt is the vxc formatter: gofmt, gofumpt, goimports and gci in one pass. Usage: vxfmt [flags] [path ...].
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/versatile-sh/vxc/fmt/app"
	"github.com/versatile-sh/vxc/fmt/lsp"
	"github.com/versatile-sh/vxc/fmt/migrate"
	"github.com/versatile-sh/vxc/kit/memory"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxfmt", moduleVersion())
		return
	}
	if _, err := memory.Apply(os.Getenv, memory.Config{}, app.DefaultMemory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	err := app.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv)
	switch {
	case err == nil:
	case errors.Is(err, app.ErrChanged), errors.Is(err, migrate.ErrNothing), errors.Is(err, lsp.ErrExitWithoutShutdown):
		os.Exit(1)
	case errors.Is(err, app.ErrFailed):
		os.Exit(2)
	default:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
