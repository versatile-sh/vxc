package measure

import (
	"bytes"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

var pageKiB = int64(os.Getpagesize() / 1024)

func treeRSSKiB(pgid int) int64 {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	var sum int64
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		stat, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		end := bytes.LastIndexByte(stat, ')')
		if end < 0 {
			continue
		}
		fields := bytes.Fields(stat[end+1:])
		if len(fields) < 22 || string(fields[2]) != strconv.Itoa(pgid) {
			continue
		}
		rss, err := strconv.ParseInt(string(fields[21]), 10, 64)
		if err == nil && pid > 0 {
			sum += rss * pageKiB
		}
	}
	return sum
}

func sampleTree(pgid int, every time.Duration, stop <-chan struct{}) *atomic.Int64 {
	var peak atomic.Int64
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			if v := treeRSSKiB(pgid); v > peak.Load() {
				peak.Store(v)
			}
			select {
			case <-stop:
				return
			case <-t.C:
			}
		}
	}()
	return &peak
}
