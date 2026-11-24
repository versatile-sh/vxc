// Command vxc runs every vxc tool from one binary: vxc lint|fmt|test [args]. Each tool also ships as its own binary.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	fmtapp "github.com/versatile-sh/vxc/fmt/app"
	"github.com/versatile-sh/vxc/fmt/lsp"
	fmtmigrate "github.com/versatile-sh/vxc/fmt/migrate"
	vxdebug "github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/kit/debug/bundle"
	"github.com/versatile-sh/vxc/kit/memory"
	lintapp "github.com/versatile-sh/vxc/lint/app"
	testapp "github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

const usage = `vxc runs the vxc tools from one binary.

Usage:
  vxc lint [flags] [dir]           the linter (vxlint)
  vxc fmt [flags] [path ...]       the formatter (vxfmt)
  vxc test [flags] [packages]      go test on the packages a change can affect (vxtest)
  vxc test stats [flags]           vxtest's run statistics
  vxc migrate [flags] [dir]        write one vxc.yml from .vxlint.yml, .vxfmt.yml or .golangci.yml
  vxc debug diff <before> <after>  compare two VXC_DEBUG bundles
  vxc version                      the version of vxc
  vxc help                         this text

Each command takes the flags of its tool: vxc lint -h, vxc fmt -h, vxc test -h.
`

func main() {
	spawntrace.Serve(os.Args)
	stop := vxdebug.Begin(os.Environ(), os.Stderr)
	code := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	rest := args[1:]
	switch args[0] {
	case "lint":
		return lint(rest, stdout, stderr)
	case "fmt":
		return format(rest, stdin, stdout, stderr)
	case "test":
		return test(rest, stdout, stderr)
	case "migrate":
		return migrateSuite(rest, stdout, stderr)
	case "debug":
		return debugBundle(rest, stdout, stderr)
	case "cacheprog":
		return testapp.CacheProg(rest, stdin, stdout, stderr)
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, "vxc", version())
		return 0
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "vxc: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

func lint(args []string, stdout, stderr io.Writer) int {
	return lintapp.Tool{Engine: "vxc-typed", Install: "go install vxc.versatile.sh/cmd/vxc/vxc-typed@latest"}.Main("vxc lint", args, stdout, stderr)
}

func format(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if _, err := memory.Apply(os.Getenv, memory.Config{}, fmtapp.DefaultMemory); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	err := fmtapp.Main(args, stdin, stdout, stderr, os.Getenv)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, fmtapp.ErrChanged), errors.Is(err, fmtmigrate.ErrNothing), errors.Is(err, lsp.ErrExitWithoutShutdown):
		return 1
	case errors.Is(err, fmtapp.ErrFailed):
		return 2
	default:
		fmt.Fprintln(stderr, err)
		return 2
	}
}

func test(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "vxc test:", err)
		return 2
	}
	if len(args) > 0 && args[0] == "stats" {
		return testapp.StatsCmd(ctx, dir, args[1:], stdout, stderr)
	}
	return testapp.Test(ctx, dir, args, stdout, stderr)
}

func debugBundle(args []string, stdout, stderr io.Writer) int {
	if len(args) != 3 || args[0] != "diff" {
		fmt.Fprint(stderr, "usage: vxc debug diff <before-bundle> <after-bundle>\n")
		return 2
	}
	before, err := bundle.Load(args[1])
	if err == nil {
		var after bundle.Bundle
		if after, err = bundle.Load(args[2]); err == nil {
			err = bundle.Diff(stdout, before, after)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "vxc debug:", err)
		return 2
	}
	return 0
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
