//go:build unix

package app

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/unix"
)

const sessionPriority = "/proc/self/autogroup"

func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func lowPriority() { niceness(10) }

func idlePriority() { niceness(19) }

func niceness(n int) {
	which := syscall.PRIO_PROCESS
	if syscall.Getpgrp() == os.Getpid() {
		which = syscall.PRIO_PGRP
	}
	_ = syscall.Setpriority(which, 0, n)
	if sid, err := unix.Getsid(0); err == nil && sid == os.Getpid() {
		_ = os.WriteFile(sessionPriority, []byte(strconv.Itoa(n)), 0)
	}
}
