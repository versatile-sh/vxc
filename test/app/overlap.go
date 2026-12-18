package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/memory"
	"github.com/versatile-sh/vxc/test/cost"
)

const (
	overlapPerCore  = 4
	overlapMost     = 16
	runnablePerCore = 2
	rampStep        = 20 * time.Millisecond
)

// FlakyPrefix starts the output line of a package that names one test which failed beside extra packages and passed without them, or failed
// with its package split and passed with it whole.
const FlakyPrefix = "vxtest: flaky: "

type overlap struct {
	pkgs   []string
	jobs   []cost.Job
	keys   map[string]cache.Key
	book   *cost.Book
	shown  bool
	limits cost.Limits

	mu     sync.Mutex
	failed map[int][]string
	extras int
	reruns int
	ramp   []time.Time
}

func newOverlap(o options, rf goFlags, pkgs []string, keys map[string]cache.Key, book *cost.Book) *overlap {
	ov := &overlap{pkgs: pkgs, jobs: book.Jobs(pkgs), keys: keys, book: book, shown: rf.verbose, failed: map[int][]string{}, limits: cost.Limits{Workers: rf.workers, MemoryKiB: o.res.memBudgetKiB()}}
	if !o.overlap || rf.pSet || o.res.procs > 0 || ov.limits.MemoryKiB <= 0 || rf.cover.on || rf.extra.bench || rf.extra.fuzz != "" {
		return ov
	}
	for i, p := range pkgs {
		k, keyed := keys[p]
		ov.jobs[i].Alone = keyed && ov.jobs[i].CrowdedKey == k.String()
	}
	cores := o.res.cpuCount()
	ov.limits.Beside = cost.Beside{
		Extra:     max(0, min(overlapPerCore*cores, cores+overlapMost)-rf.workers),
		Cores:     float64(cores),
		MemoryKiB: min(ov.limits.MemoryKiB, freeKiB()/2),
		Room:      func(j cost.Job) bool { return ov.room(j, cores, time.Now()) },
	}
	return ov
}

var freeKiB = func() int64 {
	free, ok := memory.Free(os.ReadFile)
	if !ok {
		return 0
	}
	return free >> 10
}

func (ov *overlap) room(j cost.Job, cores int, now time.Time) bool {
	ov.mu.Lock()
	defer ov.mu.Unlock()
	ov.ramp = slices.DeleteFunc(ov.ramp, func(t time.Time) bool { return now.Sub(t) >= rampStep })
	if len(ov.ramp) >= max(1, cores) || !idle(readStat()) || freeKiB() < 4*j.RSSKiB {
		return false
	}
	ov.ramp = append(ov.ramp, now)
	ov.extras++
	return true
}

var readStat = func() string {
	raw, _ := os.ReadFile("/proc/stat")
	return string(raw)
}

func idle(stat string) bool {
	cores, running := 0, -1
	for line := range strings.Lines(stat) {
		name, rest, _ := strings.Cut(line, " ")
		switch n, ofCore := strings.CutPrefix(name, "cpu"); {
		case ofCore && n != "":
			cores++
		case name == "procs_running":
			if v, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil {
				running = v
			}
		}
	}
	return running >= 0 && running <= runnablePerCore*cores
}

func (ov *overlap) again(i int, crowded func() bool, r outcome) bool {
	ov.mu.Lock()
	defer ov.mu.Unlock()
	if _, second := ov.failed[i]; second || !r.failed || !crowded() {
		return false
	}
	names := []string{}
	for _, e := range testOutcomes(r.output) {
		if e.Action == "fail" {
			names = append(names, e.Test)
		}
	}
	ov.failed[i] = names
	ov.reruns++
	return true
}

func (ov *overlap) settle(i int, r outcome, stderr io.Writer) outcome {
	ov.mu.Lock()
	names, second := ov.failed[i]
	ov.mu.Unlock()
	if !r.failed && len(r.cutFailed) > 0 {
		r = ov.flaky(ov.pkgs[i], r, r.cutFailed, "with its package split and passed with it whole")
	}
	if !second {
		return r
	}
	pkg := ov.pkgs[i]
	if r.failed {
		fmt.Fprintf(stderr, "vxtest: %s failed beside waiting packages and failed again without them\n", pkg)
		return r
	}
	if e, ok := ov.book.Get(pkg); ok {
		if k, keyed := ov.keys[pkg]; keyed {
			e.CrowdedKey = k.String()
			ov.book.Record(pkg, e)
		}
	}
	if len(names) == 0 {
		names = []string{"the package"}
	}
	return ov.flaky(pkg, r, names, "beside waiting packages and passed without them")
}

func (ov *overlap) flaky(pkg string, r outcome, names []string, how string) outcome {
	var lines, text []byte
	for _, n := range names {
		line := FlakyPrefix + n + " failed " + how + "\n"
		lines, text = append(lines, outputEvent(pkg, line)...), append(text, line...)
	}
	if at := bytes.IndexByte(r.output, '\n'); at >= 0 {
		r.output = slices.Concat(r.output[:at+1], lines, r.output[at+1:])
	}
	if !ov.shown {
		r.summary = string(text) + r.summary
	}
	return r
}

func (ov *overlap) note(stderr io.Writer) {
	if ov.extras > 0 {
		fmt.Fprintf(stderr, "vxtest: %d packages ran beside the %d of -p, because their recorded runs mostly wait; %d ran again after a failure there\n", ov.extras, ov.limits.Workers, ov.reruns)
	}
}
