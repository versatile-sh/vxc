package app

import (
	"os"
	"path"
	"runtime/debug"
	"strconv"
	"strings"
)

func delegateEnv(avail, own int64, getenv func(string) string) []string {
	var env []string
	if share := max(avail-own, avail/2); getenv("GOMEMLIMIT") == "" && share > 0 {
		env = append(env, "GOMEMLIMIT="+strconv.FormatInt(share, 10))
	}
	if getenv("GOGC") == "" {
		env = append(env, "GOGC=100")
	}
	return env
}

func ownLimit() int64 { return debug.SetMemoryLimit(-1) }

func availableMemory() int64 {
	if n := cgroupLimit(); n > 0 {
		return n
	}
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemAvailable:" {
			kb, _ := strconv.ParseInt(f[1], 10, 64)
			return kb << 10
		}
	}
	return 0
}

func cgroupLimit() int64 {
	var limit int64
	rel := "/"
	if b, err := os.ReadFile("/proc/self/cgroup"); err == nil {
		if _, p, ok := strings.Cut(strings.TrimSpace(string(b)), "0::"); ok {
			rel = p
		}
	}
	for dir := path.Join("/sys/fs/cgroup", rel); strings.HasPrefix(dir, "/sys/fs/cgroup"); dir = path.Dir(dir) {
		if b, err := os.ReadFile(path.Join(dir, "memory.max")); err == nil {
			if n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil && n > 0 && (limit == 0 || n < limit) {
				limit = n
			}
		}
		if dir == "/sys/fs/cgroup" {
			break
		}
	}
	return limit
}
