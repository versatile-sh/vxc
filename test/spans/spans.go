// Package spans records where one vxtest run spends wall, CPU and memory: phase spans and child processes, as JSON lines
// in the record shape of vtc's trace; with no recorder in the context every call is a no-op that allocates nothing.
package spans

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// Var is the environment variable that names the trace file; the -trace-spans flag wins over it.
const Var = "VXTEST_TRACE"

// Schema is the record format version written as "v" on every line.
const Schema = 1

// Host is a trace owned by the program that runs vxtest in process: ids, the clock origin and whole-line writes are its own.
type Host interface {
	NextID() uint64
	Elapsed() time.Duration
	WriteLine(line []byte)
}

type sink struct {
	host   Host
	pid    int
	mu     sync.Mutex
	spans  []row
	spawns map[string]*tally
}

type frame struct {
	s  *sink
	id uint64
}

type ctxKey struct{}

type row struct {
	phase, name string
	wall, cpu   time.Duration
}

type tally struct {
	n         int
	wall, cpu time.Duration
}

// Within returns ctx recording into h under its span parent, so vxtest's records join the host's trace.
func Within(ctx context.Context, h Host, parent uint64) context.Context {
	if h == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, &frame{s: &sink{host: h, pid: os.Getpid(), spawns: map[string]*tally{}}, id: parent})
}

// On reports whether ctx carries a trace.
func On(ctx context.Context) bool { return from(ctx) != nil }

func from(ctx context.Context) *frame {
	f, _ := ctx.Value(ctxKey{}).(*frame)
	return f
}

// Recorder is a trace file this process owns; it is safe for concurrent use.
type Recorder struct {
	sink  *sink
	now   func() time.Time
	f     *os.File
	path  string
	start time.Time
	u0    usage
	ids   atomic.Uint64
	mu    sync.Mutex
	err   error
}

// Open starts a recorder that appends to path, creating it and its folder when missing; now is the clock of every record.
func Open(path string, now func() time.Time) (*Recorder, error) {
	if path == "" {
		return nil, errors.New("trace: empty file name")
	}
	if now == nil {
		return nil, errors.New("trace: no clock")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	r := &Recorder{now: now, f: f, path: path, start: now(), u0: readUsage()}
	r.sink = &sink{host: r, pid: os.Getpid(), spawns: map[string]*tally{}}
	return r, nil
}

// NextID returns a fresh record id.
func (r *Recorder) NextID() uint64 { return r.ids.Add(1) }

// Elapsed returns the time since Open on the monotonic clock.
func (r *Recorder) Elapsed() time.Duration { return r.now().Sub(r.start) }

// WriteLine appends one record line to the file.
func (r *Recorder) WriteLine(line []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := r.f.Write(line); err != nil && r.err == nil {
		r.err = err
	}
}

// Context returns ctx carrying r as the root of every span and spawn below it; a nil r returns ctx unchanged.
func (r *Recorder) Context(ctx context.Context) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, &frame{s: r.sink})
}

// Close writes the run record of command and, with w set, the three summary lines, then closes the file.
func (r *Recorder) Close(command string, w io.Writer) error {
	if r == nil {
		return nil
	}
	wall, u := r.Elapsed(), readUsage()
	self, child := u.self()-r.u0.self(), u.children()-r.u0.children()
	r.sink.write(runRecord{
		V: Schema, Kind: "run", PID: r.sink.pid, PPID: os.Getppid(), Command: command, GOOS: runtime.GOOS, StartUnixMS: r.start.UnixMilli(),
		WallUS: wall.Microseconds(), CPUUS: self.Microseconds(), ChildCPUUS: child.Microseconds(), RSSKiB: u.rssKiB, ChildRSSKiB: u.childRSSKiB,
		Attrs: map[string]any{"gomaxprocs": runtime.GOMAXPROCS(0), "numcpu": runtime.NumCPU()},
	})
	if w != nil {
		r.sink.mu.Lock()
		writeSummary(w, r.path, wall, self, child, u.rssKiB, u.childRSSKiB, r.sink.spans, r.sink.spawns)
		r.sink.mu.Unlock()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return errors.Join(r.err, r.f.Close())
}

// Span is one timed phase; a nil Span, which Start returns when tracing is off, ignores every call.
type Span struct {
	s           *sink
	id, parent  uint64
	phase, name string
	start       time.Duration
	u0          usage
	attrs       []attr
}

type attr struct {
	key string
	str string
	num int64
	isN bool
}

// Start opens a span of phase named name under the span ctx carries and returns the context of its children.
func Start(ctx context.Context, phase, name string) (context.Context, *Span) {
	f := from(ctx)
	if f == nil {
		return ctx, nil
	}
	s := &Span{s: f.s, id: f.s.host.NextID(), parent: f.id, phase: phase, name: name, start: f.s.host.Elapsed(), u0: readUsage()}
	return context.WithValue(ctx, ctxKey{}, &frame{s: f.s, id: s.id}), s
}

// Str sets a text attribute of the span.
func (s *Span) Str(key, value string) {
	if s == nil {
		return
	}
	s.attrs = append(s.attrs, attr{key: key, str: value})
}

// Int sets a number attribute of the span.
func (s *Span) Int(key string, value int64) {
	if s == nil {
		return
	}
	s.attrs = append(s.attrs, attr{key: key, num: value, isN: true})
}

// End closes the span and writes its record.
func (s *Span) End() {
	if s == nil {
		return
	}
	end, u := s.s.host.Elapsed(), readUsage()
	cpu, child := u.self()-s.u0.self(), u.children()-s.u0.children()
	s.s.write(spanRecord{
		V: Schema, Kind: "span", PID: s.s.pid, ID: s.id, Parent: s.parent, Phase: s.phase, Name: s.name,
		StartUS: s.start.Microseconds(), EndUS: end.Microseconds(), WallUS: (end - s.start).Microseconds(),
		CPUUS: cpu.Microseconds(), ChildCPUUS: child.Microseconds(), RSSKiB: u.rssKiB, Attrs: attrMap(s.attrs),
	})
	s.s.mu.Lock()
	s.s.spans = append(s.s.spans, row{phase: s.phase, name: s.name, wall: end - s.start, cpu: cpu + child})
	s.s.mu.Unlock()
}

func (s *sink) write(v any) {
	line, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.host.WriteLine(append(line, '\n'))
}

func attrMap(attrs []attr) map[string]any {
	if len(attrs) == 0 {
		return nil
	}
	m := make(map[string]any, len(attrs))
	for _, a := range attrs {
		if a.isN {
			m[a.key] = a.num
		} else {
			m[a.key] = a.str
		}
	}
	return m
}

type spanRecord struct {
	V          int            `json:"v"`
	Kind       string         `json:"kind"`
	PID        int            `json:"pid"`
	ID         uint64         `json:"id"`
	Parent     uint64         `json:"parent"`
	Phase      string         `json:"phase"`
	Name       string         `json:"name"`
	StartUS    int64          `json:"start_us"`
	EndUS      int64          `json:"end_us"`
	WallUS     int64          `json:"wall_us"`
	CPUUS      int64          `json:"cpu_us"`
	ChildCPUUS int64          `json:"child_cpu_us"`
	RSSKiB     int64          `json:"rss_kib"`
	Attrs      map[string]any `json:"attrs,omitempty"`
}

type spawnRecord struct {
	V        int    `json:"v"`
	Kind     string `json:"kind"`
	PID      int    `json:"pid"`
	ID       uint64 `json:"id"`
	Parent   uint64 `json:"parent"`
	Cmd      string `json:"cmd"`
	Args     string `json:"args"`
	StartUS  int64  `json:"start_us"`
	EndUS    int64  `json:"end_us"`
	WallUS   int64  `json:"wall_us"`
	UserUS   int64  `json:"user_us"`
	SysUS    int64  `json:"sys_us"`
	CPUUS    int64  `json:"cpu_us"`
	RSSKiB   int64  `json:"rss_kib"`
	Exit     int    `json:"exit"`
	Detached bool   `json:"detached,omitempty"`
	Error    string `json:"error,omitempty"`
}

type runRecord struct {
	V           int            `json:"v"`
	Kind        string         `json:"kind"`
	PID         int            `json:"pid"`
	PPID        int            `json:"ppid"`
	Command     string         `json:"command"`
	GOOS        string         `json:"goos"`
	StartUnixMS int64          `json:"start_unix_ms"`
	WallUS      int64          `json:"wall_us"`
	CPUUS       int64          `json:"cpu_us"`
	ChildCPUUS  int64          `json:"child_cpu_us"`
	RSSKiB      int64          `json:"rss_kib"`
	ChildRSSKiB int64          `json:"child_rss_kib"`
	Attrs       map[string]any `json:"attrs"`
}
