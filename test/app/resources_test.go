package app

import (
	"slices"
	"testing"
)

func TestParseResources(t *testing.T) {
	sizes := map[string]int64{"512": 512 << 10, "512M": 512 << 10, "8G": 8 << 20, "1.5g": 3 << 19, "64KiB": 64, "0": 0}
	for in, want := range sizes {
		if got, ok := parseSize(in); !ok || got != want {
			t.Errorf("parseSize(%q) = %d %v, want %d", in, got, ok, want)
		}
	}
	for _, bad := range []string{"x", "-1G", "8Q"} {
		if _, ok := parseSize(bad); ok {
			t.Errorf("parseSize(%q) accepted", bad)
		}
	}
	if set, err := parseCPUSet("0-3,8"); err != nil || !slices.Equal(set, []int{0, 1, 2, 3, 8}) {
		t.Errorf("cpuset %v %v", set, err)
	}
	if _, err := parseCPUSet("3-1"); err == nil {
		t.Error("cpuset 3-1 accepted")
	}
	if i, n, err := parseShard("2/4"); err != nil || i != 2 || n != 4 {
		t.Errorf("shard %d %d %v", i, n, err)
	}
	for _, bad := range []string{"0/4", "5/4", "1", "a/b"} {
		if _, _, err := parseShard(bad); err == nil {
			t.Errorf("shard %q accepted", bad)
		}
	}
}

func TestResourceDefaults(t *testing.T) {
	r := resources{memory: "auto"}
	if r.gomaxprocs(4) != 0 || len(r.env(4)) != 0 {
		t.Errorf("no flag must leave the test binaries' GOMAXPROCS and GOMEMLIMIT alone: %v", r.env(4))
	}
	r = resources{cpus: 8, memory: "4G"}
	if w := r.workers(0, false); w != 8 {
		t.Errorf("workers %d", w)
	}
	if w := r.workers(2, true); w != 2 || r.gomaxprocs(2) != 4 {
		t.Errorf("-p 2 with 8 cpus: workers %d threads %d", w, r.gomaxprocs(2))
	}
	if env := r.env(2); !slices.Equal(env, []string{"GOMAXPROCS=4", "GOMEMLIMIT=2097152KiB"}) {
		t.Errorf("env %v", env)
	}
	r = resources{procs: 3, threads: 2, memory: "0"}
	if r.workers(9, true) != 3 || !slices.Equal(r.env(3), []string{"GOMAXPROCS=2"}) {
		t.Errorf("explicit procs and threads: %d %v", r.workers(9, true), r.env(3))
	}
}
