// Command vxtest runs go test on only the packages a change can affect: vxtest [flags and go test flags] [packages].
// vxtest last reprints the failures of the last run.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	vxdebug "github.com/versatile-sh/vxc/kit/debug"
	"github.com/versatile-sh/vxc/test/app"
)

func main() {
	if handled, code := app.Serve(os.Args, os.Stdout, os.Stderr); handled {
		os.Exit(code)
	}
	stop := vxdebug.Begin(os.Environ(), os.Stderr)
	code := run()
	stop()
	os.Exit(code)
}

func run() int {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxtest", moduleVersion())
		return 0
	}
	if len(os.Args) > 1 && os.Args[1] == "cacheprog" {
		return app.CacheProg(os.Args[2:], os.Stdin, os.Stdout, os.Stderr)
	}
	if len(os.Args) == 2 && os.Args[1] == "linktool" {
		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(os.Stderr, "vxtest:", err)
			return 2
		}
		return app.LinkTool(context.Background(), dir, os.Args[2:], os.Stdout, os.Stderr)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if len(os.Args) > 1 && os.Args[1] == "cache" {
		defer stop()
		return app.CacheCmd(ctx, os.Args[2:], os.Stdout, os.Stderr)
	}
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "vxtest:", err)
		return 2
	}
	var code int
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		code = app.StatsCmd(ctx, dir, os.Args[2:], os.Stdout, os.Stderr)
	} else if len(os.Args) > 1 && os.Args[1] == "last" {
		code = app.LastCmd(ctx, dir, os.Args[2:], os.Stdout, os.Stderr)
	} else {
		code = app.Test(ctx, dir, os.Args[1:], os.Stdout, os.Stderr)
	}
	stop()
	return code
}

func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
