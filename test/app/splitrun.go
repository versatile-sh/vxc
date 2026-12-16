package app

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/recovery"
	"github.com/versatile-sh/vxc/test/resultcache"
)

type splitGroup struct {
	parts        []part
	together     bool
	lead         sync.Once
	starts, ends []chan struct{}
	left         atomic.Int32
	closed       []sync.Once
	guard        recovery.Guard
	mu           sync.Mutex
	turns        []*cost.Turn
	again, whole atomic.Bool
}

func newSplitGroup(parts []part, together bool) *splitGroup {
	g := &splitGroup{parts: parts, together: together, closed: make([]sync.Once, len(parts))}
	g.left.Store(int32(min(len(parts), math.MaxInt32)))
	for range parts {
		g.starts, g.ends = append(g.starts, make(chan struct{})), append(g.ends, make(chan struct{}))
	}
	return g
}

func (g *splitGroup) crowded() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.ContainsFunc(g.turns, (*cost.Turn).Crowded)
}

func (g *splitGroup) occupy(n int, turn *cost.Turn, lead func() (again bool)) (again bool) {
	g.mu.Lock()
	g.turns = append(g.turns, turn)
	g.mu.Unlock()
	g.lead.Do(func() {
		go func() {
			defer g.guard.Done(func() {
				for i := range g.ends {
					g.end(i)
				}
			})
			if lead() {
				g.whole.Store(true)
				g.again.Store(true)
			}
		}()
	})
	mine := []int{n}
	if g.together {
		mine = g.all()
	}
	for _, i := range mine {
		close(g.starts[i])
	}
	for _, i := range mine {
		<-g.ends[i]
	}
	g.guard.Rethrow()
	return g.again.CompareAndSwap(true, false)
}

func (g *splitGroup) all() []int {
	out := make([]int, len(g.parts))
	for i := range out {
		out[i] = i
	}
	return out
}

func (g *splitGroup) end(n int) { g.closed[n].Do(func() { close(g.ends[n]) }) }

func (g *splitGroup) run(n int, f func()) {
	<-g.starts[n]
	f()
	if g.left.Add(-1) > 0 {
		g.end(n)
	}
}

type unit struct{ pkg, part int }

func sharesPlace(job cost.Job, n int) bool { return job.Waits() && float64(n)*job.Cores() <= 1 }

func splitUnits(pkgs []cost.Job, splits [][]part, share bool) (units []unit, jobs []cost.Job, of [][]int, groups []*splitGroup) {
	of, groups = make([][]int, len(pkgs)), make([]*splitGroup, len(pkgs))
	for i, job := range pkgs {
		if len(splits[i]) == 0 {
			of[i] = []int{len(units)}
			units, jobs = append(units, unit{i, 0}), append(jobs, job)
			continue
		}
		together := share && sharesPlace(job, len(splits[i]))
		groups[i] = newSplitGroup(splits[i], together)
		if together {
			job.Seconds, job.RSSKiB = longestPart(splits[i]), job.RSSKiB*int64(len(splits[i]))
			of[i] = []int{len(units)}
			units, jobs = append(units, unit{i, 0}), append(jobs, job)
			continue
		}
		for n, part := range splits[i] {
			job.Seconds = part.seconds
			of[i] = append(of[i], len(units))
			units, jobs = append(units, unit{i, n}), append(jobs, job)
		}
	}
	return units, jobs, of, groups
}

type partRun struct {
	cmd     *exec.Cmd
	err     error
	seconds float64
	log     string
	out     bytes.Buffer
}

type splitResult struct {
	slow    bool
	runs    []partRun
	begun   time.Time
	elapsed float64
	failed  []string
	err     error
}

func (s *splitResult) logs() []string {
	out := make([]string, len(s.runs))
	for i := range s.runs {
		out[i] = s.runs[i].log
	}
	return out
}

func (s *splitResult) spent() float64 {
	sum := 0.0
	for _, r := range s.runs {
		sum += r.seconds
	}
	return sum
}

func (s *splitResult) entry(whole float64, parts []part) cost.Entry {
	var e cost.Entry
	planned := 0.0
	for _, p := range parts {
		planned += p.seconds
	}
	if e.Seconds = s.spent(); planned > 0 && whole > 0 {
		e.Seconds *= whole / planned
	}
	for _, r := range s.runs {
		if r.cmd != nil && r.cmd.ProcessState != nil {
			e.CPUSeconds += cpuSeconds(r.cmd.ProcessState)
			e.RSSKiB = max(e.RSSKiB, peakKiB(r.cmd.ProcessState))
		}
	}
	return e
}

func (g *splitGroup) execute(conv converter, pkg, logf string, names []string, timeout time.Duration, newCmd func(log string, only []string) *exec.Cmd, killNote func(error) string, out *bytes.Buffer) *splitResult {
	res := &splitResult{runs: make([]partRun, len(g.parts))}
	var stop atomic.Bool
	var begun sync.Once
	var start time.Time
	var wg recovery.Group
	for n := range g.parts {
		r := &res.runs[n]
		r.log = logf + "." + strconv.Itoa(n)
		wg.Spawn(func() {
			g.run(n, func() {
				if stop.Load() {
					return
				}
				from := time.Now()
				begun.Do(func() { start = from })
				r.cmd, r.err = converted(conv, func() *exec.Cmd { return newCmd(r.log, g.parts[n].args(g.parts)) }, pkg, &r.out, plainRun, plainRun, killNote)
				r.seconds = time.Since(from).Seconds()
				if r.err != nil {
					stop.Store(true)
				}
			})
		})
	}
	wg.Wait()
	res.begun, res.elapsed = start, time.Since(start).Seconds()
	for i := range res.runs {
		r := &res.runs[i]
		if r.err != nil {
			res.err = cmp.Or(res.err, r.err)
			for _, e := range testOutcomes(r.out.Bytes()) {
				if e.Action == "fail" && !strings.Contains(e.Test, "/") {
					res.failed = append(res.failed, e.Test)
				}
			}
		}
	}
	slices.Sort(res.failed)
	res.failed = slices.Compact(res.failed)
	if res.err != nil {
		return res
	}
	if tooLongWhole(res.spent(), timeout) {
		res.slow, res.err = true, errors.New("the parts together come near -timeout")
		return res
	}
	streams := make([][]byte, len(res.runs))
	for i := range res.runs {
		streams[i] = res.runs[i].out.Bytes()
	}
	res.err = mergeParts(out, conv, pkg, names, streams, res.elapsed)
	return res
}

type mergeLine struct {
	occurrence, kind, phase, rank int
	at                            time.Time
	raw                           []byte
}

var passLine, okLead, noneLine = []byte(`"Output":"PASS\n"`), []byte(`"Output":"ok  \t`), []byte(`"Output":"testing: warning: no tests to run\n"`)

func kindOfTest(name string) int {
	switch {
	case strings.HasPrefix(name, "Fuzz"):
		return 1
	case strings.HasPrefix(name, "Example"):
		return 2
	}
	return 0
}

func mergeParts(out *bytes.Buffer, conv converter, pkg string, names []string, streams [][]byte, elapsed float64) error {
	rank := make(map[string]int, len(names))
	for i, n := range names {
		rank[n] = i
	}
	var lines []mergeLine
	var head []byte
	loose, none := map[string]int{}, 0
	for s, stream := range streams {
		seen := map[string]int{}
		at, runs, resumed := mergeLine{rank: -1}, map[string]int{}, map[string]bool{}
		for raw := range bytes.SplitSeq(stream, []byte("\n")) {
			if len(raw) == 0 {
				continue
			}
			action, _ := stringAfter(raw, `"Action":"`)
			test, _ := stringAfter(raw, `"Test":"`)
			if test == "" {
				switch {
				case action == "start":
					if head == nil {
						head = raw
					}
					continue
				case action == "output" && bytes.Contains(raw, noneLine):
					none++
					continue
				case action != "output" || bytes.Contains(raw, passLine) || bytes.Contains(raw, okLead):
					continue
				}
				text, _ := stringAfter(raw, `"Output":"`)
				if seen[text]++; s > 0 && seen[text] <= loose[text] {
					continue
				}
				loose[text] = max(loose[text], seen[text])
				at.raw = raw
				lines = append(lines, at)
				continue
			}
			top, _, _ := strings.Cut(test, "/")
			if test == top {
				switch action {
				case "run":
					runs[top]++
					resumed[top] = false
				case "cont":
					resumed[top] = true
				}
			}
			at = mergeLine{occurrence: runs[top], kind: kindOfTest(top), rank: len(names)}
			if r, ok := rank[top]; ok {
				at.rank = r
			}
			if resumed[top] {
				at.phase, at.rank = 1, 0
				stamp, _ := stringAfter(raw, `"Time":"`)
				at.at, _ = time.Parse(time.RFC3339Nano, stamp)
			}
			at.raw = raw
			lines = append(lines, at)
		}
	}
	slices.SortStableFunc(lines, func(a, b mergeLine) int {
		return cmp.Or(cmp.Compare(a.occurrence, b.occurrence), cmp.Compare(a.kind, b.kind), cmp.Compare(a.phase, b.phase), cmp.Compare(a.rank, b.rank), a.at.Compare(b.at))
	})
	emit := func(raw []byte) {
		out.Write(raw)
		out.WriteByte('\n')
	}
	if head != nil {
		emit(head)
	}
	for _, l := range lines {
		emit(l.raw)
	}
	var end bytes.Buffer
	in, finish, err := conv(pkg, &end)
	if err != nil {
		return err
	}
	note := ""
	if none == len(streams) {
		note = noTestsNote
		_, _ = io.WriteString(in, "testing: warning: no tests to run\n")
	}
	fmt.Fprintf(in, "\x16PASS\nok  \t%s\t%.3fs%s\n", pkg, elapsed, note)
	if err := finish(); err != nil {
		return err
	}
	for raw := range bytes.SplitSeq(end.Bytes(), []byte("\n")) {
		if action, _ := stringAfter(raw, `"Action":"`); action == "output" {
			emit(raw)
		}
	}
	return json.NewEncoder(out).Encode(event{Time: time.Now(), Action: "pass", Package: pkg, Elapsed: elapsed})
}

func splitKey(k cache.Key) cache.Key { return resultcache.ArgsKey(k, []string{"vxtest-split"}) }

func wholeKey(k cache.Key) cache.Key { return resultcache.ArgsKey(k, []string{"vxtest-passed-whole"}) }

func splitNote(pkg string, s *splitResult, whole error) string {
	if s.slow {
		return fmt.Sprintf("vxtest: %s: its %d processes together came near -timeout, which counts for the whole package; it ran again whole and that is the result", pkg, len(s.runs))
	}
	what := "a process without a failed test"
	if len(s.failed) > 0 {
		what = strings.Join(s.failed, ", ")
	}
	if whole != nil {
		return fmt.Sprintf("vxtest: %s: %s failed in one of %d processes, and the package failed again run whole; the result is that of the whole run", pkg, what, len(s.runs))
	}
	return fmt.Sprintf("vxtest: %s: %s failed only with the package split across %d processes and the package passed run whole, which is the result; its tests depend on each other or on something they share, or one is flaky; it is never split again", pkg, what, len(s.runs))
}
