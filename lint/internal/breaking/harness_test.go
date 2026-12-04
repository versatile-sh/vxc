package breaking_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const (
	goMod       = "module example.com/m\n\ngo 1.22\n"
	undoc       = "package m\n\nfunc Missing() {}\n"
	cpuBudget   = 10 * time.Second
	wallCeiling = 10 * time.Minute
	cpuPoll     = 100 * time.Millisecond
)

var (
	binary  string
	goCache string
)

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	dir, err := os.MkdirTemp("", "vxlint-breaking")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	binary = filepath.Join(dir, "vxlint")
	build := exec.Command("go", "build", "-o", binary, "../../cmd/vxlint")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	cache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		panic(err)
	}
	goCache = strings.TrimSpace(string(cache))
	return m.Run()
}

type scenario struct {
	name       string
	files      map[string]string
	setup      func(dir string) error
	args       []string
	env        []string
	exit       int
	stderr     []string
	stdout     []string
	absent     []string
	rssPerByte int64
}

type result struct {
	exit           int
	stdout, stderr string
	maxRSS         int64
}

func materialize(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func run(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()
	return runBinary(t, binary, dir, env, args...)
}

func runBinary(t *testing.T, bin, dir string, env []string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), wallCeiling)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "XDG_CACHE_HOME="+t.TempDir(), "GOCACHE="+goCache), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var overspent atomic.Bool
	done := make(chan struct{})
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		watchCPU(cmd.Process.Pid, done, &overspent)
	}()
	err := cmd.Wait()
	close(done)
	<-watched
	if cmd.ProcessState != nil && cmd.ProcessState.UserTime()+cmd.ProcessState.SystemTime() > cpuBudget {
		overspent.Store(true)
	}
	if overspent.Load() {
		t.Fatalf("vxlint %v spent more than %v of CPU\nstderr: %s", args, cpuBudget, errOut.String())
	}
	if ctx.Err() != nil {
		t.Fatalf("vxlint %v made no progress for %v of wall time\nstderr: %s", args, wallCeiling, errOut.String())
	}
	var exit *exec.ExitError
	code := 0
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	var rss int64
	if usage, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
		rss = usage.Maxrss << 10
	}
	return result{code, out.String(), errOut.String(), rss}
}

func watchCPU(pid int, done <-chan struct{}, overspent *atomic.Bool) {
	tick := time.NewTicker(cpuPoll)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-tick.C:
			if processCPU(pid) > cpuBudget {
				overspent.Store(true)
				_ = syscall.Kill(-pid, syscall.SIGKILL)
				return
			}
		}
	}
}

func processCPU(pid int) time.Duration {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw[bytes.LastIndexByte(raw, ')')+1:]))
	if len(fields) < 13 {
		return 0
	}
	utime, _ := strconv.ParseInt(fields[11], 10, 64)
	stime, _ := strconv.ParseInt(fields[12], 10, 64)
	return time.Duration(utime+stime) * 10 * time.Millisecond
}

func noCrash(t *testing.T, r result) {
	t.Helper()
	for _, mark := range []string{"panic:", "fatal error:", "goroutine ", "runtime error"} {
		if strings.Contains(r.stderr, mark) {
			t.Errorf("vxlint crashed (%q in stderr):\n%.600s", mark, r.stderr)
		}
	}
}

func check(t *testing.T, sc scenario) {
	t.Helper()
	files := map[string]string{}
	for k, v := range sc.files {
		files[k] = v
	}
	if _, ok := files["go.mod"]; !ok {
		files["go.mod"] = goMod
	}
	dir := materialize(t, files)
	t.Cleanup(func() { _ = exec.Command("chmod", "-R", "u+rwX", dir).Run() })
	if sc.setup != nil {
		if err := sc.setup(dir); err != nil {
			t.Fatal(err)
		}
	}
	args := sc.args
	if args == nil {
		args = []string{"."}
	}
	r := run(t, dir, sc.env, args...)
	noCrash(t, r)
	if r.exit != sc.exit {
		t.Errorf("exit = %d, want %d\nstdout: %.400s\nstderr: %.400s", r.exit, sc.exit, r.stdout, r.stderr)
	}
	for _, want := range sc.stderr {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("stderr lacks %q:\n%.600s", want, r.stderr)
		}
	}
	for _, want := range sc.stdout {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("stdout lacks %q:\n%.600s", want, r.stdout)
		}
	}
	if limit := sc.rssPerByte * inputBytes(files); !raceEnabled && limit > 0 && r.maxRSS > limit {
		t.Errorf("peak RSS %d MiB exceeds %d bytes per input byte (%d MiB)", r.maxRSS>>20, sc.rssPerByte, limit>>20)
	}
	for _, bad := range sc.absent {
		if strings.Contains(r.stdout+r.stderr, bad) {
			t.Errorf("output holds %q:\n%.600s%.600s", bad, r.stdout, r.stderr)
		}
	}
}

func table(t *testing.T, scenarios []scenario) {
	t.Helper()
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) { check(t, sc) })
	}
}

func inputBytes(files map[string]string) int64 {
	var n int64
	for name, body := range files {
		if strings.HasSuffix(name, ".go") {
			n += int64(len(body))
		}
	}
	return n
}
