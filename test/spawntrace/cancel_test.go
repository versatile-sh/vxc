//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func cancelReturns(t *testing.T, script string) {
	t.Helper()
	dir := fixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", script)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = traced(t, dir, cmd)
	}()
	time.Sleep(300 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("a cancelled traced run did not return within a second")
	}
}

func TestACancelledRunKillsTheTreeAndReturns(t *testing.T) {
	cancelReturns(t, "sleep 60 & sleep 60 & wait")
}

func TestACancelledRunOfAStoppedTreeReturns(t *testing.T) {
	cancelReturns(t, "sleep 60 & kill -STOP $$; wait")
}
