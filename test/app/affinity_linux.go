package app

import (
	"syscall"

	"golang.org/x/sys/unix"
)

func applyProcess(r resources) error {
	if len(r.cpuset) > 0 {
		var set unix.CPUSet
		for _, c := range r.cpuset {
			set.Set(c)
		}
		if err := unix.SchedSetaffinity(0, &set); err != nil {
			return err
		}
	}
	if r.nice != 0 {
		return syscall.Setpriority(syscall.PRIO_PROCESS, 0, r.nice)
	}
	return nil
}
