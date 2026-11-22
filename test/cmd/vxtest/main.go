// Command vxtest runs go test on only the packages a change can affect: vxtest [flags] [packages] [-- go test flags].
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/versatile-sh/vxc/test/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "vxtest:", err)
		os.Exit(2)
	}
	code := app.Test(ctx, dir, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
