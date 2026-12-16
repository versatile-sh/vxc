package app

import (
	"runtime"
	"testing"
)

func TestAsManyProcessesRunAsGoTestWouldRun(t *testing.T) {
	for _, procs := range []int{1, runtime.NumCPU() + 3} {
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(procs))
		for _, tc := range []struct {
			name    string
			r       resources
			goflags string
			flags   []string
			want    int
		}{
			{"GOMAXPROCS, not the processors of the machine", resources{}, "", nil, procs},
			{"GOFLAGS=-p", resources{}, "-p=5", nil, 5},
			{"-p", resources{}, "", []string{"-p", "6"}, 6},
			{"-p over GOFLAGS", resources{}, "-p=5", []string{"-p=6"}, 6},
			{"-cpus", resources{cpus: 2}, "", nil, 2},
			{"-cpuset", resources{cpuset: []int{0, 3, 4}}, "", nil, 3},
			{"-p over -cpus", resources{cpus: 2}, "", []string{"-p=6"}, 6},
			{"-procs over everything", resources{procs: 7, cpus: 2}, "-p=5", []string{"-p=6"}, 7},
		} {
			g := flagsFrom(map[string]string{"GOFLAGS": tc.goflags}, tc.flags)
			if got := tc.r.workers(g.workers, g.pSet); got != tc.want {
				t.Errorf("GOMAXPROCS %d, %s: %d processes at once, want %d", procs, tc.name, got, tc.want)
			}
		}
	}
}

func TestNoMoreTestBinariesAreLinkedAtOnceThanThereAreProcessors(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	for flag, want := range map[string]int{"-p=1": 1, "-p=4": 4, "-p=24": 4} {
		g := flagsFrom(map[string]string{}, []string{flag})
		if got := (resources{}).builders(g.workers, g.pSet); got != want {
			t.Errorf("%s: %d at once, want %d", flag, got, want)
		}
	}
	if got := (resources{cpus: 2}).builders(24, true); got != 2 {
		t.Errorf("-cpus 2: %d at once, want 2", got)
	}
}
