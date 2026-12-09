//go:build unix

package app_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func slowGolangci(t *testing.T) (pids string) {
	t.Helper()
	bin := t.TempDir()
	pids = filepath.Join(bin, "pids")
	script := "#!/bin/sh\n[ \"$1\" = --version ] && echo 'golangci-lint has version 2.15.0 built with go1.26 from x on y' && exit 0\n[ \"$1\" = run ] || exit 3\nsleep 120 &\necho $$ $! > '" + pids + ".tmp'\nmv '" + pids + ".tmp' '" + pids + "'\nwait\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	return pids
}

func running(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}

func TestATimeoutKillsTheDelegatedChildAndItsDescendants(t *testing.T) {
	pids := slowGolangci(t)
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": formatterConfig})
	tool := app.Tool{
		Reproduced: func(root, config string) []string { return []string{"gci", "gofmt", "goimports"} },
		Format:     func(root, config, name, generated string) ([]port.Finding, error) { return nil, nil },
	}
	var out, errOut bytes.Buffer
	start := time.Now()
	if got := tool.Main("vxlint", []string{"-timeout", "3s", dir}, &out, &errOut); got != 4 {
		t.Fatalf("status %d, want 4; stderr %q", got, errOut.String())
	}
	if time.Since(start) > 20*time.Second {
		t.Fatalf("the timeout took %v", time.Since(start))
	}
	data, err := os.ReadFile(pids)
	if err != nil {
		t.Fatalf("the delegated child never started: %v", err)
	}
	fields := strings.Fields(string(data))
	if len(fields) != 2 {
		t.Fatalf("pids file %q", data)
	}
	for _, f := range fields {
		pid, err := strconv.Atoi(f)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
		for range 100 {
			if !running(pid) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if running(pid) {
			t.Errorf("process %d outlived the timeout", pid)
		}
	}
}
