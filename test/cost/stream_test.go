package cost_test

import (
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/test/cost"
)

type gauge struct {
	mu      sync.Mutex
	running map[string]bool
	with    map[string][]string
	most    int
	order   []string
}

func newGauge() *gauge { return &gauge{running: map[string]bool{}, with: map[string][]string{}} }

func (g *gauge) enter(job string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	for o := range g.running {
		g.with[o], g.with[job] = append(g.with[o], job), append(g.with[job], o)
	}
	g.running[job] = true
	g.order = append(g.order, job)
	g.most = max(g.most, len(g.running))
	return len(g.running)
}

func (g *gauge) leave(job string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.running, job)
}

func queued(n int) <-chan int {
	ready := make(chan int, n)
	for i := range n {
		ready <- i
	}
	close(ready)
	return ready
}

func waiting(seconds float64) cost.Entry {
	return cost.Entry{Seconds: seconds, CPUSeconds: seconds / 10, RSSKiB: 10}
}

func TestWaitingJobsRunBesideTheWorkersWithinEveryBound(t *testing.T) {
	free := cost.Beside{Extra: 8, Cores: 2, MemoryKiB: 1000}
	with := func(change func(*cost.Beside)) cost.Beside {
		b := free
		change(&b)
		return b
	}
	for name, tc := range map[string]struct {
		entry  cost.Entry
		beside cost.Beside
		want   int
	}{
		"all of them":            {waiting(5), free, 6},
		"the count":              {waiting(5), with(func(b *cost.Beside) { b.Extra = 1 }), 3},
		"off":                    {waiting(5), cost.Beside{}, 2},
		"the cores":              {cost.Entry{Seconds: 10, CPUSeconds: 5, RSSKiB: 10}, free, 4},
		"the memory":             {waiting(5), with(func(b *cost.Beside) { b.MemoryKiB = 50 }), 5},
		"a computing job":        {cost.Entry{Seconds: 10, CPUSeconds: 5.1, RSSKiB: 10}, free, 2},
		"a job of several cores": {cost.Entry{Seconds: 1, CPUSeconds: 4, RSSKiB: 10}, free, 2},
		"no CPU recorded":        {cost.Entry{Seconds: 10, RSSKiB: 10}, free, 2},
		"no peak recorded":       {cost.Entry{Seconds: 10, CPUSeconds: 1}, free, 2},
		"no room":                {waiting(5), with(func(b *cost.Beside) { b.Room = func(cost.Job) bool { return false } }), 2},
	} {
		t.Run(name, func(t *testing.T) {
			jobs := []string{"a", "b", "c", "d", "e", "f"}
			runs := make([]cost.Job, len(jobs))
			for i := range runs {
				runs[i] = cost.Job{Entry: tc.entry, Known: true}
			}
			g, full, reached := newGauge(), make(chan struct{}), sync.Once{}
			cost.Within(runs, queued(len(jobs)), cost.Limits{Workers: 2, MemoryKiB: 1000, Beside: tc.beside}, func(i int, _ *cost.Turn) bool {
				if g.enter(jobs[i]) == tc.want {
					reached.Do(func() { close(full) })
				}
				<-full
				g.leave(jobs[i])
				return false
			})
			if len(g.order) != len(jobs) {
				t.Fatalf("%d runs, want each job once: %v", len(g.order), g.order)
			}
			if g.most != tc.want {
				t.Fatalf("%d at once, want %d", g.most, tc.want)
			}
		})
	}
}

func TestARunThatAsksForItRunsAgainOnceWithNoJobOverTheWorkers(t *testing.T) {
	jobs := []string{"a", "b", "c", "d", "e"}
	runs := make([]cost.Job, len(jobs))
	for i := range runs {
		runs[i] = cost.Job{Entry: waiting(float64(10 - i)), Known: true}
	}
	g, full := newGauge(), make(chan struct{})
	crowded := map[string][]bool{}
	var mu sync.Mutex
	cost.Within(runs, queued(len(jobs)), cost.Limits{Workers: 2, Beside: cost.Beside{Extra: 8, Cores: 2, MemoryKiB: 1000}}, func(i int, turn *cost.Turn) bool {
		name := jobs[i]
		mu.Lock()
		second := len(crowded[name]) == 1
		mu.Unlock()
		if second {
			name += " again"
		}
		if g.enter(name) == len(jobs) {
			close(full)
		}
		<-full
		defer g.leave(name)
		mu.Lock()
		defer mu.Unlock()
		crowded[jobs[i]] = append(crowded[jobs[i]], turn.Crowded())
		return !second && i < 3
	})
	for i, j := range jobs {
		want := []bool{true, false}
		if i >= 3 {
			want = want[:1]
		}
		if !slices.Equal(crowded[j], want) {
			t.Errorf("%s: crowded %v, want %v", j, crowded[j], want)
		}
	}
	if len(g.order) != 8 || slices.ContainsFunc(g.order[:5], func(n string) bool { return len(n) > 1 }) {
		t.Errorf("order %v, want the second runs after every first one", g.order)
	}
}

func TestNoJobStartsOverTheWorkersBesideOneThatRunsAlone(t *testing.T) {
	jobs := []string{"alone", "b", "c", "d", "e", "f"}
	runs := make([]cost.Job, len(jobs))
	for i := range runs {
		runs[i] = cost.Job{Entry: waiting(float64(10 - i)), Known: true, Alone: i == 0}
	}
	g := newGauge()
	var others sync.WaitGroup
	others.Add(len(jobs) - 1)
	cost.Within(runs, queued(len(jobs)), cost.Limits{Workers: 2, Beside: cost.Beside{Extra: 8, Cores: 2, MemoryKiB: 1000}}, func(i int, turn *cost.Turn) bool {
		g.enter(jobs[i])
		defer g.leave(jobs[i])
		if i == 0 {
			others.Wait()
		} else {
			others.Done()
		}
		if turn.Crowded() {
			t.Errorf("%s ran with more than the workers", jobs[i])
		}
		return false
	})
	if g.most > 2 {
		t.Fatalf("%d at once beside a job that runs alone, want at most the 2 workers", g.most)
	}
}

func TestExpectFollowsTheOrderAndTheBoundsOfTheRun(t *testing.T) {
	computing := func(s float64) cost.Job {
		return cost.Job{Entry: cost.Entry{Seconds: s, CPUSeconds: s, RSSKiB: 10}, Known: true}
	}
	waits := func(s float64) cost.Job { return cost.Job{Entry: waiting(s), Known: true} }
	beside := cost.Beside{Extra: 8, Cores: 2, MemoryKiB: 1000}
	for name, tc := range map[string]struct {
		jobs []cost.Job
		lim  cost.Limits
		want float64
	}{
		"nothing":                        {nil, cost.Limits{Workers: 2}, 0},
		"longest first":                  {[]cost.Job{waits(1), waits(2), waits(3)}, cost.Limits{Workers: 2}, 3},
		"one worker":                     {[]cost.Job{waits(1), waits(2), waits(3)}, cost.Limits{Workers: 1}, 6},
		"waiting ones beside the worker": {[]cost.Job{waits(1), waits(2), waits(3)}, cost.Limits{Workers: 1, Beside: beside}, 3},
		"computing ones do not":          {[]cost.Job{computing(1), computing(2), computing(3)}, cost.Limits{Workers: 1, Beside: beside}, 6},
		"an unknown one takes no time":   {[]cost.Job{{}, waits(2)}, cost.Limits{Workers: 1}, 2},
		"the memory":                     {[]cost.Job{waits(2), waits(2)}, cost.Limits{Workers: 2, MemoryKiB: 15}, 4},
	} {
		if got := cost.Expect(tc.jobs, tc.lim); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: %v s, want %v", name, got, tc.want)
		}
	}
}

func BenchmarkExpect1000(b *testing.B) {
	jobs := make([]cost.Job, 1000)
	for i := range jobs {
		jobs[i] = cost.Job{Entry: cost.Entry{Seconds: float64(i%97) / 10, CPUSeconds: float64(i%13) / 40, RSSKiB: 20 << 10}, Known: true}
	}
	for b.Loop() {
		cost.Expect(jobs, cost.Limits{Workers: 8, MemoryKiB: 16 << 20, Beside: cost.Beside{Extra: 16, Cores: 8, MemoryKiB: 16 << 20}})
	}
}
