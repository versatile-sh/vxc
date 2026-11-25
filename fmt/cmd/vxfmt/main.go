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
	vxdebug "github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/memory"
)

func main() {
	stop := vxdebug.Begin(os.Environ(), os.Stderr)
	code := run()
	stop()
	os.Exit(code)
}

func run() int {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxfmt", moduleVersion())
		return 0
	}
	if _, err := memory.Apply(os.Getenv, memory.Config{}, app.DefaultMemory); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	err := app.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv)
	switch {
	case err == nil:
	case errors.Is(err, app.ErrChanged), errors.Is(err, migrate.ErrNothing), errors.Is(err, lsp.ErrExitWithoutShutdown):
		return 1
	case errors.Is(err, app.ErrFatal):
		return 3
	case errors.Is(err, app.ErrFailed):
		return 2
	default:
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return 0
}

func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
