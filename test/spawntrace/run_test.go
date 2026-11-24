//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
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
