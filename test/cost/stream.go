package cost

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/versatile-sh/vxc/test/recovery"
)

// Job is one run to start: the recorded run it is expected to repeat, Known when there is one, and Alone, which keeps every job that would
// start over Workers away while it runs.
type Job struct {
	Entry
	Known bool
	Alone bool
}

// Jobs returns the job of each package, from its record.
func (b *Book) Jobs(pkgs []string) []Job {
	out := make([]Job, len(pkgs))
	for i, p := range pkgs {
		out[i].Entry, out[i].Known = b.Get(p)
	}
	return out
}

// Limits bounds the runs of Within: Workers at once within MemoryKiB of recorded peaks (0: no budget), and Beside these
// the jobs that only waited when recorded.
type Limits struct {
	Workers   int
	MemoryKiB int64
	Beside    Beside
}

// Beside lets up to Extra waiting jobs run over Workers while the recorded cores of all running ones stay within Cores and their peaks
// within MemoryKiB, none of them is Alone and Room, asked before each start, agrees.
type Beside struct {
	Extra     int
	Cores     float64
	MemoryKiB int64
	Room      func(Job) bool
}

// MaxWaitingCores is the most cores a job may have kept busy when recorded to count as waiting.
const MaxWaitingCores = 0.5

const roomPoll = 20 * time.Millisecond

// Cores is how many cores the recorded run kept busy: its CPU seconds over its wall seconds, or 1 when either is not recorded.
func (e Entry) Cores() float64 {
	if e.Seconds <= 0 || e.CPUSeconds <= 0 {
		return 1
	}
	return e.CPUSeconds / e.Seconds
}

// Waits reports whether the recorded run mostly waited: its time, CPU and peak are recorded and it kept at most MaxWaitingCores busy.
func (e Entry) Waits() bool {
	return e.Seconds > 0 && e.CPUSeconds > 0 && e.RSSKiB > 0 && e.Cores() <= MaxWaitingCores
}

// Turn is one run of a job.
type Turn struct {
	crowded atomic.Bool
	i       int
	job     Job
}

// Crowded reports whether more than Workers jobs ran at some time since this run started.
func (t *Turn) Crowded() bool { return t.crowded.Load() }

func (t *Turn) before(o *Turn) bool {
	c := compareJobs(t.job, o.job)
	return c < 0 || c == 0 && t.i < o.i
}

type ended struct {
	turn  *Turn
	again bool
}

type stream struct {
	jobs    []Job
	lim     Limits
	queue   []*Turn
	again   []*Turn
	running map[*Turn]bool
	sorted  bool
}

// Within runs the jobs as Stream does, with limits that may let waiting ones run beside the Workers. A job whose run returns true runs once
// more when the queue is empty, as one that is Alone.
func Within(jobs []Job, ready <-chan int, lim Limits, run func(i int, t *Turn) (again bool)) {
	s := &stream{jobs: jobs, lim: lim, running: map[*Turn]bool{}}
	done := make(chan ended)
	var guard recovery.Guard
	for {
		for drained := false; ready != nil && !drained; {
			select {
			case i, ok := <-ready:
				if !ok {
					ready = nil
					break
				}
				s.queue = append(s.queue, &Turn{i: i, job: jobs[i]})
			default:
				drained = true
			}
		}
		if ready == nil && len(s.queue)+len(s.again)+len(s.running) == 0 {
			break
		}
		t, refused := s.next()
		if t != nil {
			s.start(t)
			e := ended{turn: t}
			go func() {
				defer guard.Done(func() { done <- e })
				e.again = run(t.i, t)
			}()
			continue
		}
		var later <-chan time.Time
		if refused {
			later = time.After(roomPoll)
		}
		select {
		case i, ok := <-ready:
			if !ok {
				ready = nil
				continue
			}
			s.queue = append(s.queue, &Turn{i: i, job: jobs[i]})
		case e := <-done:
			delete(s.running, e.turn)
			if e.again {
				t := &Turn{i: e.turn.i, job: e.turn.job}
				t.job.Alone = true
				s.again = append(s.again, t)
			}
		case <-later:
		}
	}
	guard.Rethrow()
}

func (s *stream) start(t *Turn) {
	s.running[t] = true
	if len(s.running) <= s.lim.Workers {
		return
	}
	for r := range s.running {
		r.crowded.Store(true)
	}
}

func (s *stream) load() (cores float64, peakKiB int64, alone bool) {
	for t := range s.running {
		cores, peakKiB, alone = cores+t.job.Cores(), peakKiB+t.job.RSSKiB, alone || t.job.Alone
	}
	return cores, peakKiB, alone
}

func (s *stream) next() (t *Turn, refused bool) {
	if len(s.running) >= s.lim.Workers {
		return s.beside()
	}
	from := &s.queue
	if len(s.queue) == 0 {
		from = &s.again
	}
	k := s.first(*from, func(*Turn) bool { return true })
	if k < 0 {
		return nil, false
	}
	t = (*from)[k]
	if _, used, _ := s.load(); s.lim.MemoryKiB > 0 && len(s.running) > 0 && used+t.job.RSSKiB > s.lim.MemoryKiB {
		return nil, false
	}
	*from = slices.Delete(*from, k, k+1)
	return t, false
}

func (s *stream) beside() (t *Turn, refused bool) {
	b := s.lim.Beside
	if len(s.queue) == 0 || len(s.running) >= s.lim.Workers+b.Extra {
		return nil, false
	}
	cores, used, alone := s.load()
	if alone {
		return nil, false
	}
	k := s.first(s.queue, func(t *Turn) bool {
		return t.job.Waits() && !t.job.Alone && cores+t.job.Cores() <= b.Cores && used+t.job.RSSKiB <= b.MemoryKiB
	})
	if k < 0 {
		return nil, false
	}
	t = s.queue[k]
	if b.Room != nil && !b.Room(t.job) {
		return nil, true
	}
	s.queue = slices.Delete(s.queue, k, k+1)
	return t, false
}

func (s *stream) first(queue []*Turn, fits func(*Turn) bool) int {
	best := -1
	for k, t := range queue {
		if fits(t) && (best < 0 || t.before(queue[best])) {
			best = k
			if s.sorted {
				break
			}
		}
	}
	return best
}

// Expect returns how many seconds Within would take for jobs that are all ready at once, each running as long as its record says and one
// without a record no time at all; Room is not asked.
func Expect(jobs []Job, lim Limits) float64 {
	lim.Workers, lim.Beside.Room = max(1, lim.Workers), nil
	s := &stream{jobs: jobs, lim: lim, running: map[*Turn]bool{}, sorted: true, queue: make([]*Turn, len(jobs))}
	for i := range jobs {
		s.queue[i] = &Turn{i: i, job: jobs[i]}
	}
	slices.SortFunc(s.queue, func(a, b *Turn) int {
		if a.before(b) {
			return -1
		}
		return 1
	})
	now, ends := 0.0, map[*Turn]float64{}
	for {
		if t, _ := s.next(); t != nil {
			s.running[t], ends[t] = true, now+t.job.Seconds
			continue
		}
		if len(s.running) == 0 {
			return now
		}
		var soonest *Turn
		for t := range s.running {
			if soonest == nil || ends[t] < ends[soonest] || ends[t] == ends[soonest] && t.i < soonest.i {
				soonest = t
			}
		}
		now = ends[soonest]
		delete(s.running, soonest)
		delete(ends, soonest)
	}
}
