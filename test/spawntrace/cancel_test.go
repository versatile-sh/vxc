//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func cancelReturns(t *testing.T, script string) {
	t.Helper()
	dir, ready := fixture(t), filepath.Join(t.TempDir(), "ready")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", strings.Replace(script, "READY", ready, 1))
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = traced(t, dir, cmd)
	}()
	for exists := false; !exists; time.Sleep(10 * time.Millisecond) {
		select {
		case <-done:
			if t.Skipped() {
				return
			}
			t.Fatal("the run ended before it was cancelled")
		default:
		}
		_, err := os.Stat(ready)
		exists = err == nil
	}
	time.Sleep(300 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(grace):
		t.Fatalf("a cancelled traced run did not return within the %v after which the tracer gives up", grace)
	}
}

func TestACancelledRunKillsTheTreeAndReturns(t *testing.T) {
	cancelReturns(t, "sleep 60 & sleep 60 & : >READY; wait")
}

func TestACancelledRunOfAStoppedTreeReturns(t *testing.T) {
	cancelReturns(t, "sleep 60 & : >READY; kill -STOP $$; wait")
}
