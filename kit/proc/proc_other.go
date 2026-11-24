//go:build !linux

package proc

import (
	"os"
	"os/exec"
)

func tie(*exec.Cmd) {}

func killDescendants(int) {}

func raise(sig os.Signal) {
	if p, err := os.FindProcess(os.Getpid()); err == nil {
		_ = p.Signal(sig)
	}
	os.Exit(1)
}
