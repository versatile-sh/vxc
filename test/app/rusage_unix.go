//go:build unix

package app

import (
	"os"
	"runtime"
	"syscall"
)

func peakKiB(ps *os.ProcessState) int64 {
	ru, ok := ps.SysUsage().(*syscall.Rusage)
	if !ok {
		return 0
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "ios" {
		return ru.Maxrss / 1024
	}
	return ru.Maxrss
}
