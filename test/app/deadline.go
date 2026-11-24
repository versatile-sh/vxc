package app

import (
	"context"
	"errors"
	"os/exec"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/versatile-sh/vxc/kit/proc"
)

var (
	quitGrace = time.Minute
	killGrace = 5 * time.Second
)

func guarded(ctx context.Context, timeout time.Duration, quit *atomic.Bool, bin string, args []string) (*exec.Cmd, context.CancelFunc) {
	if timeout <= 0 {
		return exec.CommandContext(ctx, bin, args...), func() {}
	}
	kctx, stop := context.WithTimeout(ctx, timeout+quitGrace)
	cmd := exec.CommandContext(kctx, bin, args...)
	cmd.Cancel = func() error {
		if ctx.Err() != nil {
			return proc.Kill(cmd)
		}
		quit.Store(true)
		return cmd.Process.Signal(syscall.SIGQUIT)
	}
	cmd.WaitDelay = killGrace
	return cmd, stop
}

func isKilled(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.String() == "signal: killed"
}
