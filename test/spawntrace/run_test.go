//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func fixture(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"a.txt": "a\n", "sub/b.txt": "b\n", "script.sh": "#!/bin/sh\ncat a.txt\n"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func traced(t *testing.T, dir string, cmd *exec.Cmd) (Trace, error) {
	t.Helper()
	cmd.Dir = dir
	tr, err := Run(cmd, []string{dir})
	if testing.Short() || errors.Is(err, ErrUnsupported) {
		t.Skip("ptrace unavailable here")
	}
	return tr, err
}

func has(tr Trace, op, path string) bool {
	return slices.Contains(tr.Reads, Read{Op: op, Path: path})
}

func TestRunListsTheFilesTheCommandAndItsChildrenRead(t *testing.T) {
	dir := fixture(t)
	var out bytes.Buffer
	cmd := exec.Command("sh", "-c", "cat a.txt; test -e missing; sh -c 'cat sub/b.txt'; ./script.sh >/dev/null; echo x > written.txt")
	cmd.Stdout = &out
	tr, err := traced(t, dir, cmd)
	if err != nil || !tr.Complete {
		t.Fatalf("err %v complete %v", err, tr.Complete)
	}
	if out.String() != "a\nb\n" {
		t.Fatalf("stdout reached the caller changed: %q", out.String())
	}
	for _, want := range []Read{
		{"open", dir + "/a.txt"}, {"stat", dir + "/missing"}, {"open", dir + "/sub/b.txt"}, {"open", dir + "/script.sh"},
	} {
		if !has(tr, want.Op, want.Path) {
			t.Errorf("missing %v in %v", want, tr.Reads)
		}
	}
	if has(tr, "open", dir+"/written.txt") {
		t.Errorf("a write-only open is not a read: %v", tr.Reads)
	}
	for _, r := range tr.Reads {
		if r.Path != dir && len(r.Path) <= len(dir) {
			t.Errorf("read outside the root: %v", r)
		}
	}
}

func TestRunKeepsTheExitErrorAndTheReads(t *testing.T) {
	dir := fixture(t)
	tr, err := traced(t, dir, exec.Command("sh", "-c", "cat a.txt; exit 3"))
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("err %v", err)
	}
	if !tr.Complete || !has(tr, "open", dir+"/a.txt") {
		t.Fatalf("reads %v complete %v", tr.Reads, tr.Complete)
	}
}

func TestRunTracesEveryThreadOfAMultiThreadedProgram(t *testing.T) {
	dir := fixture(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), childEnv+"="+dir)
	tr, err := traced(t, dir, cmd)
	if err != nil || !tr.Complete || !has(tr, "open", dir+"/a.txt") {
		t.Fatalf("err %v complete %v reads %v", err, tr.Complete, tr.Reads)
	}
}

func TestRunDoesNotRunTheCommandWhenTracingIsNotArmed(t *testing.T) {
	armed.Store(false)
	defer armed.Store(true)
	dir := fixture(t)
	marker := filepath.Join(dir, "ran")
	_, err := Run(exec.Command("sh", "-c", "touch "+marker), []string{dir})
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err %v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the command ran")
	}
}

func TestFilterTracesEveryCallOfTheTableAndNothingElse(t *testing.T) {
	for _, action := range []uint32{0x7ff00000, 0x7fc00000} {
		f := buildFilter(action)
		if got, want := len(f), len(calls)+6; got != want {
			t.Fatalf("filter has %d instructions, want %d", got, want)
		}
		if f[len(f)-1].K != action || f[len(f)-2].K != 0x7fff0000 || f[2].K != action {
			t.Fatalf("filter does not end in allow then %#x: %+v", action, f[len(f)-2:])
		}
	}
}

func TestNotificationSeesWhatPtraceSees(t *testing.T) {
	if testing.Short() || !notifySupported() {
		t.Skip("seccomp user notification unavailable here")
	}
	defer ptraceOnly.Store(false)
	dir := fixture(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "fixture"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	cases := map[string]func() *exec.Cmd{
		"a tree of shells": func() *exec.Cmd {
			return exec.Command("sh", "-c", "cat a.txt; test -e missing; sh -c 'cat sub/b.txt'; ./script.sh; echo x > written.txt; ls sub; cd sub && cat ../a.txt")
		},
		"an exit code":                 func() *exec.Cmd { return exec.Command("sh", "-c", "cat a.txt; exit 3") },
		"a child outliving its parent": func() *exec.Cmd { return exec.Command("sh", "-c", "(sleep 0.2; cat sub/b.txt) & cat a.txt") },
		"read-only git": func() *exec.Cmd {
			return exec.Command("sh", "-c", "git rev-parse HEAD; git ls-files; git cat-file -p HEAD:a.txt")
		},
		"a multi-threaded program": func() *exec.Cmd {
			cmd := exec.Command(exe)
			cmd.Env = append(os.Environ(), childEnv+"="+dir)
			return cmd
		},
	}
	for name, command := range cases {
		var traces [2]Trace
		var outs, errs [2]string
		for i, only := range []bool{false, true} {
			ptraceOnly.Store(only)
			var out bytes.Buffer
			cmd := command()
			cmd.Dir, cmd.Stdout = dir, &out
			tr, err := Run(cmd, []string{dir})
			if errors.Is(err, ErrUnsupported) {
				t.Skip("tracing unavailable here")
			}
			traces[i], outs[i], errs[i] = tr, out.String(), fmt.Sprint(err)
		}
		if len(traces[1].Reads) == 0 || !traces[1].Complete {
			t.Fatalf("%s: ptrace saw nothing: %+v", name, traces[1])
		}
		if !slices.Equal(traces[0].Reads, traces[1].Reads) || traces[0].Complete != traces[1].Complete || outs[0] != outs[1] || errs[0] != errs[1] {
			t.Errorf("%s: notification %+v %q %s, ptrace %+v %q %s", name, traces[0], outs[0], errs[0], traces[1], outs[1], errs[1])
		}
	}
}

func TestNotificationLeavesTheCommandUntraced(t *testing.T) {
	if testing.Short() || !notifySupported() {
		t.Skip("seccomp user notification unavailable here")
	}
	own, err := os.ReadFile("/proc/self/status")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := exec.Command("sh", "-c", "grep TracerPid /proc/self/status")
	cmd.Stdout = &out
	if _, err := Run(cmd, nil); errors.Is(err, ErrUnsupported) {
		t.Skip("tracing unavailable here")
	} else if err != nil {
		t.Fatal(err)
	}
	want := ""
	for line := range strings.Lines(string(own)) {
		if strings.HasPrefix(line, "TracerPid:") {
			want = strings.Join(strings.Fields(line), " ")
		}
	}
	if got := strings.Join(strings.Fields(out.String()), " "); got != want {
		t.Fatalf("the command ran under another tracer than this test: %q, want %q", got, want)
	}
}

func TestRunDoesNotRunTheCommandOnceTracingIsDisabled(t *testing.T) {
	disabled.Store(true)
	defer disabled.Store(false)
	marker := filepath.Join(fixture(t), "ran")
	if _, err := Run(exec.Command("sh", "-c", "touch "+marker), nil); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err %v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the command ran")
	}
}

func TestTraceReturnsItsThreadToTheScheduler(t *testing.T) {
	sleeper := exec.Command("sleep", "60")
	sleeper.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	started := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		err := sleeper.Start()
		runtime.UnlockOSThread()
		attached, done := make(chan error, 1), make(chan result, 1)
		trace(0, 0, nil, attached, make(chan struct{}), done)
		started <- err
	}()
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = sleeper.Process.Kill()
		_ = sleeper.Wait()
	}()
	for range 20 {
		cmd := exec.Command("true")
		if _, err := Run(cmd, nil); errors.Is(err, ErrUnsupported) {
			break
		}
	}
	time.Sleep(50 * time.Millisecond)
	if !running(t, sleeper.Process.Pid) {
		t.Fatal("a child started from the tracer's thread died with it")
	}
}

func running(t *testing.T, pid int) bool {
	t.Helper()
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	state := b[bytes.LastIndexByte(b, ')')+2]
	return state != 'Z' && state != 'X'
}

func TestATracerNeverReapsAChildItDidNotStart(t *testing.T) {
	if testing.Short() {
		t.Skip("ptrace")
	}
	type outcome struct {
		plain, root error
		skip        bool
	}
	got := make(chan outcome, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		plain, root := exec.Command("sleep", "0.05"), exec.Command("sleep", "0.3")
		if err := plain.Start(); err != nil {
			got <- outcome{plain: err}
			return
		}
		plainDone := make(chan error, 1)
		go func() {
			time.Sleep(150 * time.Millisecond)
			plainDone <- plain.Wait()
		}()
		if err := root.Start(); err != nil {
			got <- outcome{plain: <-plainDone, root: err}
			return
		}
		attached, done := make(chan error, 1), make(chan result, 1)
		trace(root.Process.Pid, root.Process.Pid, nil, attached, make(chan struct{}), done)
		got <- outcome{plain: <-plainDone, root: root.Wait(), skip: <-attached != nil}
	}()
	o := <-got
	if o.skip {
		t.Skip("ptrace unavailable here")
	}
	if o.plain != nil || o.root != nil {
		t.Fatalf("a child the tracer did not start lost its exit: plain %v, traced %v", o.plain, o.root)
	}
}
