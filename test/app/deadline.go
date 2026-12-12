package app

import (
	"context"
	"errors"
	"os/exec"
	"slices"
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
		return command(ctx, "", bin, args...), func() {}
	}
	kctx, stop := context.WithTimeout(ctx, timeout+quitGrace)
	cmd := command(kctx, "", bin, args...)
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

func (e environment) command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	path, err := e.lookPath(name)
	if err != nil {
		return &exec.Cmd{Path: name, Args: append([]string{name}, args...), Dir: dir, Err: err}
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	if e.scoped {
		cmd.Env = slices.Clone(e.vars)
	}
	return cmd
}

func command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	return envFrom(ctx).command(ctx, dir, name, args...)
}
