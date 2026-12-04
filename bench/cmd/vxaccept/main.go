// Command vxaccept is the acceptance harness: golangci-lint and vxc on the repositories pinned in accept/repos.jsonl,
// one side at a time or both with their comparison; accept/README.md describes it.
package main

import (
	"context"
	"os"
	"os/signal"
	"time"

	"github.com/versatile-sh/vxc/bench/app/accept"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := accept.Main(ctx, os.Args[1:], accept.Env{Getenv: os.Getenv, Now: time.Now, Out: os.Stdout, Err: os.Stderr})
	stop()
	os.Exit(code)
}
