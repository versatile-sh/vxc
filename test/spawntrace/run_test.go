//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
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
	f := buildFilter()
	if got, want := len(f), len(calls)+6; got != want {
		t.Fatalf("filter has %d instructions, want %d", got, want)
	}
	if f[len(f)-1].K != 0x7ff00000 || f[len(f)-2].K != 0x7fff0000 {
		t.Fatalf("filter does not end in allow then trace: %+v", f[len(f)-2:])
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

func setuidHelper(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"fusermount3", "fusermount", "passwd", "su", "mount", "umount", "chsh", "newgrp", "sudo", "ping"} {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
			return path
		}
	}
	return ""
}

func TestRunGivesUpOnAPrivilegedExecSoTheCallerRunsItUntraced(t *testing.T) {
	helper := setuidHelper(t)
	if testing.Short() || helper == "" {
		t.Skip("no setuid helper on this runner")
	}
	dir := fixture(t)
	marker := filepath.Join(dir, "after")
	cmd := exec.Command("sh", "-c", `"$0" -V >/dev/null 2>&1; touch "`+marker+`"`, helper)
	tr, err := traced(t, dir, cmd)
	if tr.Complete {
		t.Fatalf("a trace that ran a setuid helper without its privilege must not be complete: err %v", err)
	}
	if err == nil {
		t.Fatal("the traced command ran on after the privileged exec")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the command went past the privileged exec")
	}
}

func TestRunKeepsTracingAnExecOfAnOrdinaryBinary(t *testing.T) {
	dir := fixture(t)
	tr, err := traced(t, dir, exec.Command("sh", "-c", "/bin/true; cat a.txt >/dev/null"))
	if err != nil || !tr.Complete || !has(tr, "open", dir+"/a.txt") {
		t.Fatalf("err %v complete %v reads %v", err, tr.Complete, tr.Reads)
	}
}

func TestElevatesFlagsOnlyFilesThatGainPrivilege(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(plain, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	if elevates(plain) || elevates(plain+".missing") {
		t.Fatal("an ordinary or missing file does not elevate")
	}
	if err := os.Chmod(plain, 0o700|os.ModeSetuid); err != nil {
		t.Fatal(err)
	}
	if !elevates(plain) {
		t.Fatal("a setuid file elevates")
	}
	if err := os.Chmod(plain, 0o700|os.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	if !elevates(plain) {
		t.Fatal("a setgid file elevates")
	}
}
