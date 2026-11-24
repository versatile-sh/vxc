//go:build unix

package debug

import (
	"runtime"
	"syscall"
)

type usageRow struct {
	cpu float64
	rss int64
}

func usage() (self, children usageRow) {
	return rusage(syscall.RUSAGE_SELF), rusage(syscall.RUSAGE_CHILDREN)
}

func rusage(who int) usageRow {
	var r syscall.Rusage
	if syscall.Getrusage(who, &r) != nil {
		return usageRow{}
	}
	rss := int64(r.Maxrss)
	if runtime.GOOS != "darwin" {
		rss <<= 10
	}
	cpu := float64(r.Utime.Sec) + float64(r.Utime.Usec)/1e6 + float64(r.Stime.Sec) + float64(r.Stime.Usec)/1e6
	return usageRow{cpu: cpu, rss: rss}
}
