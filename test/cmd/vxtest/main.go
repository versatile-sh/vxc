// Command vxtest runs go test on only the packages a change can affect: vxtest [flags] [packages] [-- go test flags].
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"

	"github.com/versatile-sh/vxc/test/app"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxtest", moduleVersion())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "cacheprog" {
		os.Exit(app.CacheProg(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "vxtest:", err)
		os.Exit(2)
	}
	var code int
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		code = app.StatsCmd(ctx, dir, os.Args[2:], os.Stdout, os.Stderr)
	} else {
		code = app.Test(ctx, dir, os.Args[1:], os.Stdout, os.Stderr)
	}
	stop()
	os.Exit(code)
}

func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
