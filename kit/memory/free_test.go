package memory

import (
	"maps"
	"testing"
)

func TestFreeIsTheLeastOfTheMachineAndEveryLimitedCgroupAbove(t *testing.T) {
	const mib = 1 << 20
	machine := map[string]string{"/proc/meminfo": "MemTotal: 99999999 kB\nMemAvailable: 8388608 kB\n"}
	v2 := map[string]string{"/proc/self/cgroup": "0::/a/b\n"}
	for _, tc := range []struct {
		name  string
		files []map[string]string
		want  int64
		ok    bool
	}{
		{"machine only", []map[string]string{machine}, 8192 * mib, true},
		{"nothing readable", nil, 0, false},
		{"v2 group less its file cache", []map[string]string{machine, v2, {"/sys/fs/cgroup/a/b/memory.max": "1073741824\n", "/sys/fs/cgroup/a/b/memory.current": "629145600\n", "/sys/fs/cgroup/a/b/memory.stat": "anon 1\ninactive_file 104857600\nactive_file 104857600\n"}}, 624 * mib, true},
		{"v2 unlimited", []map[string]string{machine, v2, {"/sys/fs/cgroup/a/b/memory.max": "max\n", "/sys/fs/cgroup/a/b/memory.current": "629145600\n"}}, 8192 * mib, true},
		{"v2 memory.high is lower", []map[string]string{machine, v2, {"/sys/fs/cgroup/a/b/memory.max": "1073741824\n", "/sys/fs/cgroup/a/b/memory.high": "536870912\n", "/sys/fs/cgroup/a/b/memory.current": "0\n"}}, 512 * mib, true},
		{"v2 limit on the parent", []map[string]string{machine, v2, {"/sys/fs/cgroup/a/b/memory.max": "max\n", "/sys/fs/cgroup/a/memory.max": "1073741824\n", "/sys/fs/cgroup/a/memory.current": "1048576\n"}}, 1023 * mib, true},
		{"v2 container that names the host's path", []map[string]string{machine, v2, {"/sys/fs/cgroup/memory.max": "1073741824\n", "/sys/fs/cgroup/memory.current": "0\n"}}, 1024 * mib, true},
		{"v1", []map[string]string{machine, {"/proc/self/cgroup": "4:memory:/x\n", "/sys/fs/cgroup/memory/x/memory.limit_in_bytes": "2147483648", "/sys/fs/cgroup/memory/x/memory.usage_in_bytes": "1073741824", "/sys/fs/cgroup/memory/x/memory.stat": "inactive_file 5\ntotal_inactive_file 536870912\n"}}, 1536 * mib, true},
		{"v1 unlimited", []map[string]string{machine, {"/proc/self/cgroup": "4:memory:/x\n", "/sys/fs/cgroup/memory/x/memory.limit_in_bytes": "9223372036854771712", "/sys/fs/cgroup/memory/x/memory.usage_in_bytes": "1073741824"}}, 8192 * mib, true},
		{"v1 container that names the host's path", []map[string]string{machine, {"/proc/self/cgroup": "4:memory:/docker/0a\n", "/sys/fs/cgroup/memory/memory.limit_in_bytes": "1073741824", "/sys/fs/cgroup/memory/memory.usage_in_bytes": "0"}}, 1024 * mib, true},
		{"over the limit", []map[string]string{machine, v2, {"/sys/fs/cgroup/a/b/memory.max": "1048576\n", "/sys/fs/cgroup/a/b/memory.current": "629145600\n"}}, 0, true},
		{"group without a machine figure", []map[string]string{v2, {"/sys/fs/cgroup/a/b/memory.max": "1048576\n", "/sys/fs/cgroup/a/b/memory.current": "0\n"}}, mib, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			for _, f := range tc.files {
				maps.Copy(files, f)
			}
			if got, ok := NewMeter(fakeFS(files)).Free(); got != tc.want || ok != tc.ok {
				t.Fatalf("Free = %d, %v; want %d, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestFreeFollowsALimitThatShrinks(t *testing.T) {
	files := map[string]string{"/proc/self/cgroup": "0::/\n", "/sys/fs/cgroup/memory.max": "1048576\n", "/sys/fs/cgroup/memory.current": "0\n"}
	m := NewMeter(fakeFS(files))
	before, _ := m.Free()
	files["/sys/fs/cgroup/memory.max"] = "4096\n"
	if after, _ := m.Free(); before != 1048576 || after != 4096 {
		t.Fatalf("Free = %d, then %d; want 1048576, then 4096", before, after)
	}
}
