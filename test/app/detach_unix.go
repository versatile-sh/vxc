//go:build unix

package app

import (
	"os"
	"os/exec"
	"syscall"
)

func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func lowPriority() { niceness(10) }

func idlePriority() { niceness(19) }

func niceness(n int) {
	which := syscall.PRIO_PROCESS
	if syscall.Getpgrp() == os.Getpid() {
		which = syscall.PRIO_PGRP
	}
	_ = syscall.Setpriority(which, 0, n)
}
