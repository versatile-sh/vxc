package memory

import (
	"path"
	"strings"
	"sync"
)

// Meter tells how many bytes new processes may still take before the machine or a memory cgroup above this process is full.
type Meter struct {
	readfile func(string) ([]byte, error)
	groups   func() []cgroup
}

type cgroup struct {
	dir, usage, cache string
	limits            []string
}

// NewMeter returns a Meter over the files of /proc and /sys/fs/cgroup that readfile reads.
func NewMeter(readfile func(string) ([]byte, error)) *Meter {
	return &Meter{readfile: readfile, groups: sync.OnceValue(func() []cgroup { return cgroupsOf(readfile) })}
}

// Free returns the least of MemAvailable and, for every cgroup with a limit, the limit less the use that is not file cache,
// never below zero; false when no source is readable.
func (m *Meter) Free() (int64, bool) {
	free, known := int64(0), false
	if info, err := m.readfile("/proc/meminfo"); err == nil {
		free, known = kbField(string(info), "MemAvailable:")
	}
	for _, g := range m.groups() {
		limit := int64(noLimit)
		for _, name := range g.limits {
			if n, ok := readBytes(m.readfile, path.Join(g.dir, name)); ok && n > 0 {
				limit = min(limit, n)
			}
		}
		if limit >= noLimit {
			continue
		}
		used, ok := readBytes(m.readfile, path.Join(g.dir, g.usage))
		if !ok {
			continue
		}
		left := max(0, limit-max(0, used-m.fileCache(g)))
		if !known || left < free {
			free, known = left, true
		}
	}
	return free, known
}

func (m *Meter) fileCache(g cgroup) int64 {
	stat, _ := m.readfile(path.Join(g.dir, "memory.stat"))
	var sum int64
	for line := range strings.SplitSeq(string(stat), "\n") {
		name, v, _ := strings.Cut(line, " ")
		if name == g.cache+"inactive_file" || name == g.cache+"active_file" {
			n, _ := parseBytes(v)
			sum += n
		}
	}
	return sum
}

func cgroupsOf(readfile func(string) ([]byte, error)) []cgroup {
	cg, _ := readfile("/proc/self/cgroup")
	v2, v1 := cgroupPaths(string(cg))
	var out []cgroup
	add := func(root, sub string, g cgroup) {
		for p := path.Join("/", sub); ; p = path.Dir(p) {
			g.dir = path.Join(root, p)
			if _, err := readfile(path.Join(g.dir, g.limits[0])); err == nil {
				out = append(out, g)
			}
			if p == "/" {
				return
			}
		}
	}
	add("/sys/fs/cgroup", v2, cgroup{usage: "memory.current", limits: []string{"memory.max", "memory.high"}})
	add("/sys/fs/cgroup/memory", v1, cgroup{usage: "memory.usage_in_bytes", cache: "total_", limits: []string{"memory.limit_in_bytes"}})
	return out
}
