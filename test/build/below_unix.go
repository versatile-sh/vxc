//go:build unix && !linux

package build

import (
	"os/exec"
	"syscall"
)

const lowestNice = 20

func startBelow(cmd *exec.Cmd, start func() error) error {
	if err := start(); err != nil {
		return err
	}
	if now, err := syscall.Getpriority(syscall.PRIO_PROCESS, 0); err == nil {
		_ = syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, min(lowestNice, now+belowTests))
	}
	return nil
}
