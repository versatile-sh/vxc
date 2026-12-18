//go:build unix

package mutate

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func gone(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return true
	}
	stat, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return false
	}
	_, state, _ := strings.Cut(string(stat), ") ")
	return strings.HasPrefix(state, "Z")
}

func TestRunCommandLeavesNoSurvivorAfterTimeout(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	script := "sleep 300 & echo $! > " + pidFile + "; wait"
	var data []byte
	for limit := 300 * time.Millisecond; !strings.HasSuffix(string(data), "\n"); limit *= 2 {
		if limit > time.Minute {
			t.Fatal("the script never started its child")
		}
		res := runCommand(context.Background(), t.TempDir(), childEnv(nil), limit, "sh", "-c", script)
		if !res.TimedOut {
			t.Fatalf("TimedOut = false, err %v", res.Err)
		}
		data, _ = os.ReadFile(pidFile)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(30 * time.Second); !gone(pid); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("descendant %d survived the timeout", pid)
		}
	}
}
