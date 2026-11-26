//go:build linux

package app_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func openPTY(t *testing.T) (master, slave *os.File) {
	t.Helper()
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	var n, unlock uint32
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, m.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); e != 0 {
		t.Fatal(e)
	}
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, m.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&n))); e != 0 {
		t.Fatal(e)
	}
	s, err := os.OpenFile("/dev/pts/"+itoa(n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	return m, s
}

func itoa(n uint32) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

func runOnTerminal(t *testing.T, name string) string {
	t.Helper()
	cfg, err := os.ReadFile(filepath.Join("testdata", "output", name+".yml"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "output", "src"))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), cfg, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	master, slave := openPTY(t)
	defer master.Close()
	app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-no-cache", "."}, slave, io.Discard)
	slave.Close()
	raw, _ := io.ReadAll(master)
	return strings.ReplaceAll(strings.ReplaceAll(string(raw), "\r", ""), dir, "<TMP>")
}

func TestReadThroughColorsOnlyOnATerminal(t *testing.T) {
	for _, name := range []string{"text-colors-true", "text-colors-false"} {
		t.Run(name+"/terminal", func(t *testing.T) {
			peer, err := os.ReadFile(filepath.Join("testdata", "output", name+".pty.peer"))
			if err != nil {
				t.Fatal(err)
			}
			if got := runOnTerminal(t, name); maskKnownGaps(got) != maskKnownGaps(string(peer)) {
				t.Errorf("terminal stdout differs from golangci-lint's\ngot:\n%q\nwant:\n%q", got, string(peer))
			}
		})
		t.Run(name+"/pipe", func(t *testing.T) {
			if plain, _, _ := runOutputCase(t, name); strings.Contains(plain, "\x1b[") {
				t.Errorf("colors written to a pipe: %q", plain)
			}
		})
	}
}
