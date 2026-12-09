// Package vxlinttest holds the helpers shared by the vxlint application test packages.
package vxlinttest

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

// RunWithPrivateCache runs the tests with XDG_CACHE_HOME in a fresh directory it removes afterwards, and returns their exit code.
func RunWithPrivateCache(m *testing.M) int {
	dir, err := os.MkdirTemp("", "vxlint-app-cache")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("XDG_CACHE_HOME", dir); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	return code
}

// Write writes the files under dir, creating their directories; a .golangci.* file removes dir's .vxlint.yml.
func Write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(filepath.Base(name), ".golangci.") {
			_ = os.Remove(filepath.Join(dir, ".vxlint.yml"))
		}
	}
}

// Failed reports whether err is a failure of the run rather than nil or app.ErrFindings.
func Failed(err error) bool { return err != nil && !errors.Is(err, app.ErrFindings) }

// PeerRun runs golangci-lint in dir with a private cache and returns its standard output.
func PeerRun(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "--allow-parallel-runners")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir())
	peer, _ := cmd.Output()
	return string(peer)
}

// RecordedCalls puts a go wrapper first on PATH that logs every call and, when failOn is set, fails every -export call not naming it.
// The returned function reads the logged calls.
func RecordedCalls(t *testing.T, failOn string) func() []string {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	script := "#!/bin/sh\necho \"$*\" >> " + log + "\n"
	if failOn != "" {
		script += "case \"$*\" in *-export*" + failOn + "*) ;; *-export*) exit 1 ;; esac\n"
	}
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script+"exec "+real+" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		raw, _ := os.ReadFile(log)
		return strings.Split(strings.TrimSpace(string(raw)), "\n")
	}
}

// RunIllTyped runs vxlint with the typed host and govet only, no delegation and no cache, on ./... from dir.
func RunIllTyped(t *testing.T, dir string) (code int, out, errOut string) {
	t.Helper()
	t.Chdir(dir)
	var o, e strings.Builder
	code = app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-typed", "govet", "./..."}, &o, &e)
	return code, o.String(), e.String()
}
