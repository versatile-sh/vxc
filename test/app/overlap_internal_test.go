package app

import (
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/cost"
)

func TestOnlyOverlapStartsMoreBinariesThanP(t *testing.T) {
	auto := resources{memory: "auto", cpus: 4}
	for name, tc := range map[string]struct {
		o    options
		rf   goFlags
		want int
	}{
		"off by default":      {options{res: auto}, goFlags{workers: 4}, 0},
		"four for each core":  {options{res: auto, overlap: true}, goFlags{workers: 4}, 12},
		"sixteen at most":     {options{res: resources{memory: "auto", cpus: 64}, overlap: true}, goFlags{workers: 64}, 16},
		"-p wins":             {options{res: auto, overlap: true}, goFlags{workers: 4, pSet: true}, 0},
		"-procs wins":         {options{res: resources{memory: "auto", procs: 4}, overlap: true}, goFlags{workers: 4}, 0},
		"no memory bound":     {options{res: resources{memory: "0"}, overlap: true}, goFlags{workers: 4}, 0},
		"a benchmark run":     {options{res: auto, overlap: true}, goFlags{workers: 4, extra: extraFlags{bench: true}}, 0},
		"a run with coverage": {options{res: auto, overlap: true}, goFlags{workers: 4, cover: coverFlags{on: true}}, 0},
	} {
		lim := newOverlap(tc.o, tc.rf, nil, nil, cost.Open("", "/repo")).limits
		if lim.Workers != tc.rf.workers || lim.Beside.Extra != tc.want {
			t.Errorf("%s: %d workers and %d extra, want %d and %d", name, lim.Workers, lim.Beside.Extra, tc.rf.workers, tc.want)
		}
	}
}

func TestExtraPackagesStartAFewAtATimeAndOnlyOnAQuietMachine(t *testing.T) {
	stat, free := readStat, freeKiB
	t.Cleanup(func() { readStat, freeKiB = stat, free })
	readStat = func() string { return "cpu 1\ncpu0 1\ncpu1 1\nprocs_running 1\nprocs_blocked 0\n" }
	freeKiB = func() int64 { return 64 << 20 }
	ov, now, j := &overlap{}, time.Unix(100, 0), cost.Job{Entry: cost.Entry{RSSKiB: 1}}
	for i, want := range []bool{true, true, false} {
		if got := ov.room(j, 2, now); got != want {
			t.Fatalf("start %d in one moment on 2 cores: %v, want %v", i+1, got, want)
		}
	}
	if !ov.room(j, 2, now.Add(rampStep)) {
		t.Error("no room after the pause")
	}
	if ov.room(cost.Job{Entry: cost.Entry{RSSKiB: 1 << 50}}, 2, now.Add(time.Second)) {
		t.Error("a package larger than the free memory got room")
	}
	readStat = func() string { return "cpu 1\ncpu0 1\ncpu1 1\nprocs_running 5\nprocs_blocked 0\n" }
	if ov.room(j, 2, now.Add(2*time.Second)) {
		t.Error("room while more is runnable than 2 cores can take")
	}
}

func TestAMachineIsIdleWhileAtMostTwoTasksPerCoreOfItCanRun(t *testing.T) {
	for stat, want := range map[string]bool{
		"cpu 1\ncpu0 1\ncpu1 1\nintr 5\nprocs_running 4\nprocs_blocked 0\n": true,
		"cpu 1\ncpu0 1\ncpu1 1\nintr 5\nprocs_running 5\nprocs_blocked 0\n": false,
		"cpu 1\ncpu0 1\nprocs_running x\n":                                  false,
		"cpu 1\ncpu0 1\n":                                                   false,
		"":                                                                  false,
	} {
		if got := idle(stat); got != want {
			t.Errorf("%q: %v, want %v", stat, got, want)
		}
	}
}
