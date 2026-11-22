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

func selfCPU() float64 { return rusageCPU(syscall.RUSAGE_SELF) }

func childrenCPU() float64 { return rusageCPU(syscall.RUSAGE_CHILDREN) }

func rusageCPU(who int) float64 {
	var ru syscall.Rusage
	if syscall.Getrusage(who, &ru) != nil {
		return 0
	}
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e9
}
