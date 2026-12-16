package memory

import (
	"errors"
	"maps"
	"testing"
)

func fakeFS(files map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if s, ok := files[p]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("absent")
	}
}

func TestAuto(t *testing.T) {
	const gib = 1 << 30
	meminfo := "MemTotal: 99999999 kB\nMemAvailable: 8388608 kB\n"
	status := "VmRSS:\t   1048576 kB\n"
	tests := []struct {
		name  string
		files map[string]string
		want  int64
		ok    bool
	}{
		{"v2 limited", map[string]string{"/proc/self/cgroup": "0::/a/b\n", "/sys/fs/cgroup/a/b/memory.max": "1073741824\n", "/proc/meminfo": meminfo, "/proc/self/status": status}, gib * 3 / 4, true},
		{"v2 max uses meminfo", map[string]string{"/proc/self/cgroup": "0::/\n", "/sys/fs/cgroup/memory.max": "max\n", "/proc/meminfo": meminfo, "/proc/self/status": status}, 9 * gib * 3 / 4, true},
		{"v1", map[string]string{"/proc/self/cgroup": "4:memory:/x\n", "/sys/fs/cgroup/memory/x/memory.limit_in_bytes": "2147483648", "/proc/meminfo": meminfo}, 2 * gib * 3 / 4, true},
		{"v1 unlimited", map[string]string{"/proc/self/cgroup": "4:memory:/x\n", "/sys/fs/cgroup/memory/x/memory.limit_in_bytes": "9223372036854771712", "/proc/meminfo": meminfo}, 8 * gib * 3 / 4, true},
		{"no cgroup file", map[string]string{"/sys/fs/cgroup/memory.max": "536870912", "/proc/meminfo": meminfo}, 512 << 20 * 3 / 4, true},
		{"meminfo only", map[string]string{"/proc/meminfo": meminfo, "/proc/self/status": status}, 9 * gib * 3 / 4, true},
		{"non-linux", map[string]string{}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Auto(fakeFS(tt.files))
			if got != tt.want || ok != tt.ok {
				t.Fatalf("Auto = %d, %v; want %d, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestCgroupMemoryMax(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"limited", map[string]string{"/proc/self/cgroup": "0::/a/b\n", "/sys/fs/cgroup/a/b/memory.max": "1073741824\n"}, "1073741824"},
		{"unlimited", map[string]string{"/proc/self/cgroup": "0::/\n", "/sys/fs/cgroup/memory.max": "max\n"}, "max"},
		{"unreadable", map[string]string{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CgroupMemoryMax(fakeFS(tt.files)); got != tt.want {
				t.Fatalf("CgroupMemoryMax = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestValidateAcceptsAuto(t *testing.T) {
	if err := (Config{Limit: "auto"}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestFreeIsWhatTheTightestCgroupLeaves(t *testing.T) {
	host := map[string]string{"/proc/meminfo": "MemTotal: 8000 kB\nMemAvailable: 4000 kB\n", "/proc/self/cgroup": "0::/a/b\n"}
	for name, tc := range map[string]struct {
		files map[string]string
		want  int64
		ok    bool
	}{
		"no cgroup limit": {map[string]string{}, 4000 << 10, true},
		"a limit of max":  {map[string]string{"/sys/fs/cgroup/a/b/memory.max": "max\n"}, 4000 << 10, true},
		"the own cgroup": {map[string]string{"/sys/fs/cgroup/a/b/memory.max": "1000000\n", "/sys/fs/cgroup/a/b/memory.current": "900000\n",
			"/sys/fs/cgroup/a/b/memory.stat": "anon 1\ninactive_file 300000\n"}, 400000, true},
		"a cgroup above":  {map[string]string{"/sys/fs/cgroup/a/memory.max": "1000000\n", "/sys/fs/cgroup/a/memory.current": "700000\n"}, 300000, true},
		"a full cgroup":   {map[string]string{"/sys/fs/cgroup/memory.max": "1000\n", "/sys/fs/cgroup/memory.current": "2000\n"}, 0, true},
		"no memory files": {map[string]string{"/proc/meminfo": ""}, 0, false},
	} {
		files := maps.Clone(host)
		maps.Copy(files, tc.files)
		got, ok := Free(fakeFS(files))
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: %d %v, want %d %v", name, got, ok, tc.want, tc.ok)
		}
	}
}
