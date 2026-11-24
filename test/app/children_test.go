//go:build linux

package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
)

var spawning = map[string]string{
	"go.mod": "module example.com/c\n\ngo 1.22\n",
	"c/c.go": "package c\n",
	"c/c_test.go": "package c\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"strconv\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
		"func TestSpawns(t *testing.T) {\n\tcmd := exec.Command(\"sleep\", \"300\")\n\tif err := cmd.Start(); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
		"\ttmp := os.Getenv(\"PIDFILE\") + \".tmp\"\n\t_ = os.WriteFile(tmp, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600)\n\t_ = os.Rename(tmp, os.Getenv(\"PIDFILE\"))\n\ttime.Sleep(time.Minute)\n}\n",
}

func alive(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return err == nil && !strings.Contains(string(b[strings.LastIndexByte(string(b), ')'):]), " Z ")
}

func TestCancelledRunKillsWhatTheTestsStarted(t *testing.T) {
	for name, extra := range map[string][]string{"cache": {"-cache", t.TempDir()}, "no-cache": {"-no-cache"}} {
		t.Run(name, func(t *testing.T) {
			env(t)
			dir := t.TempDir()
			write(t, dir, spawning)
			pidfile := filepath.Join(t.TempDir(), "pid")
			t.Setenv("PIDFILE", pidfile)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan int, 1)
			go func() {
				done <- app.Test(ctx, dir, append([]string{"-all"}, extra...), new(strings.Builder), new(strings.Builder))
			}()
			var sleeper int
			for range 400 {
				if b, err := os.ReadFile(pidfile); err == nil {
					sleeper, _ = strconv.Atoi(string(b))
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			if sleeper == 0 {
				cancel()
				t.Fatal("the test never started its process")
			}
			t.Cleanup(func() { _ = os.RemoveAll(pidfile); killPID(sleeper) })
			cancel()
			select {
			case <-done:
			case <-time.After(30 * time.Second):
				t.Fatal("the run did not return after its context was cancelled")
			}
			for range 100 {
				if !alive(sleeper) {
					return
				}
				time.Sleep(50 * time.Millisecond)
			}
			t.Errorf("process %d started by a test outlived the cancelled run", sleeper)
		})
	}
}

func killPID(pid int) { _ = syscall.Kill(pid, syscall.SIGKILL) }
