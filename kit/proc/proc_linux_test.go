package proc_test

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/proc"
)

func TestMain(m *testing.M) {
	switch os.Getenv("PROC_TEST_ROLE") {
	case "parent":
		parent()
	default:
		os.Exit(m.Run())
	}
}

func parent() {
	if os.Getenv("PROC_TEST_IGNORE") == "1" {
		signal.Ignore(os.Interrupt)
	}
	if os.Getenv("PROC_TEST_REAP") == "1" {
		proc.Reap()
		proc.OnSignal(func() { _ = os.WriteFile(os.Getenv("PROC_TEST_MARK"), []byte("ran"), 0o600) })
	}
	cmd := exec.Command("sh", "-c", "sleep 20 & echo $! ; wait")
	out, _ := cmd.StdoutPipe()
	if _, err := proc.Start(cmd); err != nil {
		os.Exit(3)
	}
	line, _ := bufio.NewReader(out).ReadString('\n')
	os.Stdout.WriteString(strconv.Itoa(cmd.Process.Pid) + " " + line)
	time.Sleep(time.Minute)
	os.Exit(0)
}

func spawnParent(t *testing.T, env ...string) (*exec.Cmd, int, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), append(env, "PROC_TEST_ROLE=parent")...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("parent said %q: %v", line, err)
	}
	f := strings.Fields(line)
	if len(f) < 2 {
		t.Fatalf("spawnParent: bad pid line %q", line)
	}
	child, err1 := strconv.Atoi(f[0])
	grand, err2 := strconv.Atoi(f[1])
	if err1 != nil || err2 != nil || child <= 1 || grand <= 1 {
		t.Fatalf("spawnParent: bad pid line %q", line)
	}
	t.Cleanup(func() { _ = syscall.Kill(grand, syscall.SIGKILL); _ = syscall.Kill(child, syscall.SIGKILL) })
	return cmd, child, grand
}

func gone(pid int, tries ...int) bool {
	n := 100
	if len(tries) > 0 {
		n = tries[0]
	}
	for range n {
		b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil || strings.Contains(string(b[strings.LastIndexByte(string(b), ')'):]), " Z ") {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func TestChildDiesWithAParentKilledByTheKernel(t *testing.T) {
	cmd, child, _ := spawnParent(t)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_, _ = cmd.Process.Wait()
	if !gone(child) {
		t.Fatalf("child %d outlived its parent", child)
	}
}

func TestReapKillsTheTreeCleansUpAndDiesByTheSignal(t *testing.T) {
	mark := filepath.Join(t.TempDir(), "mark")
	cmd, child, grand := spawnParent(t, "PROC_TEST_REAP=1", "PROC_TEST_MARK="+mark)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	err := cmd.Wait()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || !exit.Sys().(syscall.WaitStatus).Signaled() || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGTERM {
		t.Fatalf("parent ended with %v, want death by SIGTERM", err)
	}
	if !gone(child) || !gone(grand) {
		t.Fatalf("tree %d/%d outlived the interrupt", child, grand)
	}
	if b, _ := os.ReadFile(mark); string(b) != "ran" {
		t.Fatal("the OnSignal function did not run")
	}
}

func TestCancelledCommandKillsDescendants(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cmd := exec.CommandContext(ctx, "sh", "-c", "sleep 20 & echo $! ; wait")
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
	cancel()
	_ = cmd.Wait()
	if !gone(grand) {
		t.Fatalf("grandchild %d outlived the cancelled command", grand)
	}
}

func TestReapLeavesAnIgnoredSignalIgnored(t *testing.T) {
	cmd, child, _ := spawnParent(t, "PROC_TEST_REAP=1", "PROC_TEST_IGNORE=1")
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if !alive(cmd.Process.Pid) || !alive(child) {
		t.Fatal("an ignored SIGINT ended the process or its child")
	}
}

func alive(pid int) bool { return !gone(pid, 1) }

func TestCancelKillsChildrenStartedWhileItRuns(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cmd := exec.CommandContext(ctx, "sh", "-c", "for i in $(seq 1 200); do sleep 21.25 & sleep 0.01; done; wait")
	release, err := proc.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	time.Sleep(300 * time.Millisecond)
	cancel()
	_ = cmd.Wait()
	time.Sleep(200 * time.Millisecond)
	if left := sleepers(); left > 0 {
		t.Fatalf("%d children outlived the cancelled command", left)
	}
}

func sleepers() int {
	entries, _ := os.ReadDir("/proc")
	n := 0
	for _, e := range entries {
		b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err == nil && strings.Contains(string(b), "sleep\x0021.25") {
			if st, err := os.ReadFile("/proc/" + e.Name() + "/stat"); err == nil && !strings.Contains(string(st[strings.LastIndexByte(string(st), ')'):]), " Z ") {
				n++
			}
		}
	}
	return n
}
