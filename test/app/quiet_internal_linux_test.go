package app

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/vxc/test/linktool"
)

func terminal(t *testing.T) (screen, typed *os.File) {
	t.Helper()
	screen, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.IoctlSetPointerInt(int(screen.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(int(screen.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	if typed, err = os.OpenFile(filepath.Join("/dev/pts", strconv.Itoa(n)), os.O_RDWR|unix.O_NOCTTY, 0); err != nil {
		t.Fatal(err)
	}
	return screen, typed
}

func TestTheStartOfABackgroundBuildIsSaidOnceToAPersonAtATerminal(t *testing.T) {
	const note = "vxtest: note: building a linker that makes edits faster, once for go1.27.3, in the background"
	for _, c := range []struct {
		name     string
		env      []string
		terminal bool
		want     string
	}{
		{name: "terminal", terminal: true, want: note + "\r\n"},
		{name: "terminal in CI", env: []string{"CI=true"}, terminal: true},
		{name: "terminal in GitHub Actions", env: []string{"GITHUB_ACTIONS=true"}, terminal: true},
		{name: "pipe"},
	} {
		t.Run(c.name, func(t *testing.T) {
			from, to, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			if c.terminal {
				from.Close()
				to.Close()
				from, to = terminal(t)
			}
			defer from.Close()
			o := options{env: environment{vars: c.env, scoped: true}}
			w := linktool.Want{Path: filepath.Join(t.TempDir(), "a", "link"), Toolchain: linktool.Toolchain{Version: "go1.27.3"}}
			for range 2 {
				o.sayLinkerIsBuilt(to, w)
			}
			if err := to.Close(); err != nil {
				t.Fatal(err)
			}
			if got, _ := io.ReadAll(from); string(got) != c.want {
				t.Errorf("said %q, want %q", got, c.want)
			}
		})
	}
}
