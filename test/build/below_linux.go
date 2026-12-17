package build

import (
	"os/exec"
	"runtime"
	"sync"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/vxc/test/recovery"
)

const (
	lowestNice  = 19
	kernelNice0 = 20
)

var belowThread = sync.OnceValue(func() chan func() {
	calls := make(chan func())
	var g recovery.Guard
	go func() {
		defer g.Catch()
		runtime.LockOSThread()
		if now, err := unix.Getpriority(unix.PRIO_PROCESS, 0); err == nil {
			_ = unix.Setpriority(unix.PRIO_PROCESS, 0, min(lowestNice, kernelNice0-now+belowTests))
		}
		for call := range calls {
			call()
		}
	}()
	return calls
})

func startBelow(_ *exec.Cmd, start func() error) error {
	var err error
	var g recovery.Guard
	done := make(chan struct{})
	belowThread() <- func() {
		defer g.Done(func() { close(done) })
		err = start()
	}
	<-done
	g.Rethrow()
	return err
}
