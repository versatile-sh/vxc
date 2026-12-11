//go:build linux && (amd64 || arm64)

package spawntrace

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func zombie(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return err == nil && stateOf(b) == 'Z'
}

func stateOf(b []byte) byte {
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == ')' {
			return b[i+2]
		}
	}
	return 0
}

func TestRunDoesNotReapAChildItsThreadStartedForSomeoneElse(t *testing.T) {
	dir := fixture(t)
	foreign := exec.Command("/bin/true")
	started := make(chan error, 1)
	prev := startTracer
	startTracer = func(f func()) {
		go func() {
			runtime.LockOSThread()
			err := foreign.Start()
			for err == nil && !zombie(foreign.Process.Pid) {
				time.Sleep(time.Millisecond)
			}
			started <- err
			f()
		}()
	}
	defer func() { startTracer = prev }()
	tr, err := traced(t, dir, exec.Command("sh", "-c", "cat a.txt >/dev/null"))
	if err != nil || !tr.Complete {
		t.Fatalf("traced run: err %v complete %v", err, tr.Complete)
	}
	if err := <-started; err != nil {
		t.Fatal(err)
	}
	if err := foreign.Wait(); err != nil {
		t.Fatalf("a child started on the tracer's thread lost its exit status to the tracer: %v", err)
	}
}
