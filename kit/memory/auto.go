package memory

import (
	"path"
	"strconv"
	"strings"
)

const autoFraction = 0.75

const noLimit = 1 << 60

// Auto returns 0.75 of the smallest memory ceiling readfile reveals: the cgroup v2 memory.max, the cgroup v1
// memory.limit_in_bytes, or MemAvailable plus the process RSS; false when none is readable.
func Auto(readfile func(string) ([]byte, error)) (int64, bool) {
	var best int64
	consider := func(n int64, ok bool) {
		if ok && n > 0 && n < noLimit && (best == 0 || n < best) {
			best = n
		}
	}
	cg, _ := readfile("/proc/self/cgroup")
	v2, v1 := cgroupPaths(string(cg))
	consider(readBytes(readfile, path.Join("/sys/fs/cgroup", v2, "memory.max")))
	consider(readBytes(readfile, path.Join("/sys/fs/cgroup/memory", v1, "memory.limit_in_bytes")))
	consider(hostAvailable(readfile))
	if best == 0 {
		return 0, false
	}
	return int64(float64(best) * autoFraction), true
}

// CgroupMemoryMax returns the memory.max of this process's cgroup v2 as written there, such as "max" or a byte count;
// empty when unreadable.
func CgroupMemoryMax(readfile func(string) ([]byte, error)) string {
	cg, _ := readfile("/proc/self/cgroup")
	v2, _ := cgroupPaths(string(cg))
	b, err := readfile(path.Join("/sys/fs/cgroup", v2, "memory.max"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func cgroupPaths(s string) (v2, v1 string) {
	v2, v1 = "/", "/"
	for _, line := range strings.Split(s, "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[0] == "0" && parts[1] == "" {
			v2 = parts[2]
		}
		for _, c := range strings.Split(parts[1], ",") {
			if c == "memory" {
				v1 = parts[2]
			}
		}
	}
	return v2, v1
}

func readBytes(readfile func(string) ([]byte, error), p string) (int64, bool) {
	b, err := readfile(p)
	if err != nil {
		return 0, false
	}
	return parseBytes(string(b))
}

func parseBytes(s string) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n, err == nil
}

func hostAvailable(readfile func(string) ([]byte, error)) (int64, bool) {
	info, err := readfile("/proc/meminfo")
	if err != nil {
		return 0, false
	}
	avail, ok := kbField(string(info), "MemAvailable:")
	if !ok {
		return 0, false
	}
	status, _ := readfile("/proc/self/status")
	rss, _ := kbField(string(status), "VmRSS:")
	return avail + rss, true
}

func kbField(s, key string) (int64, bool) {
	for _, line := range strings.Split(s, "\n") {
		if rest, ok := strings.CutPrefix(line, key); ok {
			f := strings.Fields(rest)
			if len(f) == 0 {
				return 0, false
			}
			n, err := strconv.ParseInt(f[0], 10, 64)
			return n << 10, err == nil
		}
	}
	return 0, false
}
