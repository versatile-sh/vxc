//go:build unix

package proc_test

import (
	"bufio"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/proc"
)

func running(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}

func TestKillAllKillsEveryStartedProcessWithItsDescendants(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 20 & echo $! ; wait")
	out, _ := cmd.StdoutPipe()
	release, err := proc.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	line, _ := bufio.NewReader(out).ReadString('\n')
	grand, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || grand <= 1 {
		t.Fatalf("bad pid line %q", line)
	}
	t.Cleanup(func() { _ = syscall.Kill(grand, syscall.SIGKILL) })
	proc.KillAll()
	_ = cmd.Wait()
	for range 100 {
		if !running(grand) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("grandchild %d outlived KillAll", grand)
}

func TestOutputKeepsTheStderrOfAFailedCommand(t *testing.T) {
	_, err := proc.Output(exec.Command("sh", "-c", "echo boom >&2; exit 3"))
	ee, ok := errors.AsType[*exec.ExitError](err)
	if !ok || ee.ExitCode() != 3 || string(ee.Stderr) != "boom\n" {
		t.Fatalf("err = %v, want exit 3 with the stderr", err)
	}
}
