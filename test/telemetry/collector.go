package telemetry

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/test/trace"
)

// Collector gathers a run's selection and package results while it executes; its methods are safe for concurrent use
// and do nothing on a nil Collector.
type Collector struct {
	mu      sync.Mutex
	run     Run
	because map[string]Reason
	all     *Reason
	pkgs    map[string]*Package
}

// NewCollector starts a run at started with its metadata.
func NewCollector(started time.Time, meta Meta) *Collector {
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &Collector{run: Run{Meta: meta, Started: started, TraceID: hex.EncodeToString(id)}, because: map[string]Reason{}, pkgs: map[string]*Package{}}
}

// SetMeta edits the run metadata that is known only after the packages load.
func (c *Collector) SetMeta(f func(*Meta)) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	f(&c.run.Meta)
}

// SetSelection records the selection and the reason per selected package; when everything was selected, the first
// reason applies to every package.
func (c *Collector) SetSelection(sel Selection, because map[string]Reason) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.run.Selection, c.because = sel, because
	if sel.All && len(sel.Why) > 0 {
		r := sel.Why[0]
		c.all = &r
	}
}

// MarkSelected records the end of the selection phase.
func (c *Collector) MarkSelected(at time.Time) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.run.SelectStart, c.run.SelectEnd = c.run.Started, at
}

// AddResult records one package from its test2json stream: whether it failed, had no test files, or came from the
// cache.
func (c *Collector) AddResult(pkg string, stream []byte, failed, noTests, cached bool) {
	if c == nil {
		return
	}
	out, took, tests, text := ParseEvents(stream)
	p := &Package{Name: pkg, Cached: cached, Elapsed: took, Tests: tests, Output: text}
	switch {
	case noTests:
		p.Outcome = NoTests
	case failed || out == Fail:
		p.Outcome = Fail
	default:
		p.Outcome = Pass
	}
	if p.Outcome != Fail {
		p.Output = ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if r, ok := c.because[pkg]; ok {
		p.Because = &r
	} else {
		p.Because = c.all
	}
	c.pkgs[pkg] = p
}

// Finish folds in the trace and the exit code and returns the complete run.
func (c *Collector) Finish(tr *trace.Trace, exit int) *Run {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.run
	r.ExitCode = exit
	r.WallS, r.CPUS = tr.Wall, tr.CPU
	r.Phases, r.Spans = tr.Phases, tr.Spans
	for name, p := range c.pkgs {
		if tp := tr.Packages[name]; tp != nil {
			p.Phases = tp.Phases
		}
		r.Packages = append(r.Packages, *p)
	}
	r.Finish()
	return &r
}
