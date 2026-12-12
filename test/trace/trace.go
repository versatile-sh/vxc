// Package trace records where a vxtest run spends its time: selection, compile, link, vet and test execution, wall
// and CPU seconds per phase and per package, with cache hits, from go's action graph and the test processes' rusage.
package trace

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// Phase is the busy wall seconds, CPU seconds, actions run and actions served from a cache of one phase.
type Phase struct {
	Wall    float64 `json:"wall_s"`
	CPU     float64 `json:"cpu_s"`
	Actions int     `json:"actions"`
	Cached  int     `json:"cached"`
}

// Package is the phases of one package and the tests its run ran and skipped.
type Package struct {
	Phases  map[string]*Phase `json:"phases"`
	Run     int               `json:"tests_run"`
	Skipped int               `json:"tests_skipped"`
}

// Span is one action that ran: its phase, package, start and end.
type Span struct {
	Phase   string    `json:"phase"`
	Package string    `json:"package"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
}

// Trace is one vxtest run: the phases summed over packages, each package, the spans of the actions that ran and the
// whole run's wall and CPU seconds.
type Trace struct {
	mu       sync.Mutex
	Schema   string              `json:"schema"`
	Phases   map[string]*Phase   `json:"phases"`
	Packages map[string]*Package `json:"packages"`
	Spans    []Span              `json:"spans"`
	Wall     float64             `json:"wall_s"`
	CPU      float64             `json:"cpu_s"`
}

// Span records the interval of an action that ran.
func (t *Trace) Span(phase, pkg string, start, end time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Spans = append(t.Spans, Span{Phase: phase, Package: pkg, Start: start, End: end})
}

// Phase names, in report order.
const (
	Select  = "select"
	Compile = "compile"
	Link    = "link"
	Vet     = "vet"
	Test    = "test"
	Go      = "go"
)

var order = []string{Select, Compile, Link, Vet, Test, Go}

var modes = map[string]string{"build": Compile, "link": Link, "vet": Vet, "test run": Test}

// Schema is the version tag of the -trace JSON document.
const Schema = "vxtest.trace/v1"

// New returns an empty trace.
func New() *Trace {
	return &Trace{Schema: Schema, Phases: map[string]*Phase{}, Packages: map[string]*Package{}}
}

// Add records one action of phase in pkg ("" for the run as a whole).
func (t *Trace) Add(phase, pkg string, wall, cpu float64, cached bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	add := func(m map[string]*Phase) {
		p := m[phase]
		if p == nil {
			p = &Phase{}
			m[phase] = p
		}
		p.Wall += wall
		p.CPU += cpu
		p.Actions++
		if cached {
			p.Cached++
		}
	}
	add(t.Phases)
	if pkg != "" {
		add(t.pkg(pkg).Phases)
	}
}

// Tests adds the tests pkg ran and skipped.
func (t *Trace) Tests(pkg string, run, skipped int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.pkg(pkg)
	p.Run += run
	p.Skipped += skipped
}

func (t *Trace) pkg(name string) *Package {
	p := t.Packages[name]
	if p == nil {
		p = &Package{Phases: map[string]*Phase{}}
		t.Packages[name] = p
	}
	return p
}

func (a action) ran() bool {
	c := string(a.Cmd)
	return c != "" && c != "null" && c != "[]"
}

type action struct {
	Mode      string
	Package   string
	TimeStart time.Time
	TimeDone  time.Time
	Cmd       json.RawMessage
	CmdUser   int64
	CmdSys    int64
}

// AddActionGraph adds the compile, link and vet actions of a go -debug-actiongraph file, those without a command as
// cached, and returns the CPU seconds of the commands, so the caller can split the go command's rusage from them.
func (t *Trace) AddActionGraph(path string) (float64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var actions []action
	if err := json.Unmarshal(raw, &actions); err != nil {
		return 0, err
	}
	var cmdCPU float64
	for _, a := range actions {
		phase, ok := modes[a.Mode]
		if ok && phase == Test && !a.TimeStart.IsZero() {
			name, _, _ := strings.Cut(a.Package, " ")
			t.Span(Test, name, a.TimeStart, a.TimeDone)
		}
		if !ok || phase == Test {
			continue
		}
		cpu := float64(a.CmdUser+a.CmdSys) / 1e9
		cmdCPU += cpu
		name, _, _ := strings.Cut(a.Package, " ")
		pkg := strings.TrimSuffix(name, ".test")
		t.Add(phase, pkg, a.TimeDone.Sub(a.TimeStart).Seconds(), cpu, !a.ran())
		if a.ran() {
			t.Span(phase, pkg, a.TimeStart, a.TimeDone)
		}
	}
	return cmdCPU, nil
}

// Line is the one-line phase summary printed at the end of a run.
func (t *Trace) Line() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var parts []string
	for _, name := range order {
		p := t.Phases[name]
		if p == nil {
			continue
		}
		s := fmt.Sprintf("%s %.1fs cpu", name, p.CPU)
		if name != Select && name != Go {
			s += fmt.Sprintf(" (%d run, %d cached)", p.Actions-p.Cached, p.Cached)
		}
		parts = append(parts, s)
	}
	run, skipped := 0, 0
	for _, p := range t.Packages {
		run += p.Run
		skipped += p.Skipped
	}
	line := fmt.Sprintf("vxtest: %.1fs wall, %.1fs cpu: %s", t.Wall, t.CPU, strings.Join(parts, ", "))
	if run+skipped > 0 {
		line += fmt.Sprintf("; tests %d run, %d skipped", run, skipped)
	}
	return line
}

// Write saves the trace as JSON.
func (t *Trace) Write(path string) error {
	t.mu.Lock()
	raw, err := json.MarshalIndent(t, "", " ")
	t.mu.Unlock()
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

// Read loads a trace written by Write.
func Read(path string) (*Trace, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t := New()
	return t, json.Unmarshal(raw, t)
}

// Slowest returns the packages ordered by their CPU seconds over every phase, most first.
func (t *Trace) Slowest() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	cpu := func(p *Package) float64 {
		var s float64
		for _, ph := range p.Phases {
			s += ph.CPU
		}
		return s
	}
	names := make([]string, 0, len(t.Packages))
	for n := range t.Packages {
		names = append(names, n)
	}
	slices.SortFunc(names, func(a, b string) int {
		switch ca, cb := cpu(t.Packages[a]), cpu(t.Packages[b]); {
		case ca > cb:
			return -1
		case ca < cb:
			return 1
		}
		return strings.Compare(a, b)
	})
	return names
}
