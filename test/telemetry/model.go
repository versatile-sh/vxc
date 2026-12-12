// Package telemetry turns one vxtest run into a versioned JSON report, JUnit XML and OTLP/HTTP JSON traces and
// metrics, with stdlib encoders only.
package telemetry

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/test/trace"
)

// Schema is the version tag of the report document.
const Schema = "vxtest.report/v1"

// Outcome values of a package or a test.
const (
	Pass    = "pass"
	Fail    = "fail"
	Skip    = "skip"
	NoTests = "no-tests"
)

// Reason is why a package was selected: the class of the first trigger, its file and the package it came through.
type Reason struct {
	Class   string `json:"class"`
	File    string `json:"file,omitempty"`
	Package string `json:"package,omitempty"`
}

// Selection is what the run chose: every package or a subset, why, and the classified changed files.
type Selection struct {
	All      bool     `json:"all"`
	Total    int      `json:"total"`
	Selected int      `json:"selected"`
	Why      []Reason `json:"why,omitempty"`
	Files    []Reason `json:"files,omitempty"`
}

// Test is one test or subtest with its outcome, recorded time and, for a failure, its output.
type Test struct {
	Name    string    `json:"name"`
	Outcome string    `json:"outcome"`
	Elapsed float64   `json:"elapsed_s"`
	End     time.Time `json:"-"`
	Output  string    `json:"output,omitempty"`
}

// Package is the result of one package: outcome, cache state, selection reason, phases and tests.
type Package struct {
	Name    string                  `json:"package"`
	Outcome string                  `json:"outcome"`
	Cached  bool                    `json:"cached"`
	Because *Reason                 `json:"selected_because,omitempty"`
	Elapsed float64                 `json:"elapsed_s"`
	Phases  map[string]*trace.Phase `json:"phases,omitempty"`
	Tests   []Test                  `json:"tests,omitempty"`
	Output  string                  `json:"output,omitempty"`
}

// Cache counts the packages served from the result cache and those that ran.
type Cache struct {
	Hits   int `json:"hits"`
	Misses int `json:"misses"`
}

// Totals counts packages and tests by outcome.
type Totals struct {
	Packages      int     `json:"packages"`
	PackagesPass  int     `json:"packages_passed"`
	PackagesFail  int     `json:"packages_failed"`
	PackagesNone  int     `json:"packages_without_tests"`
	Tests         int     `json:"tests"`
	TestsPassed   int     `json:"tests_passed"`
	TestsFailed   int     `json:"tests_failed"`
	TestsSkipped  int     `json:"tests_skipped"`
	SelectedShare float64 `json:"selection_share"`
}

// Meta is where and with what the run happened.
type Meta struct {
	Vxtest    string            `json:"vxtest,omitempty"`
	GoVersion string            `json:"go_version,omitempty"`
	Revision  string            `json:"revision,omitempty"`
	Base      string            `json:"base,omitempty"`
	BaseRev   string            `json:"base_rev,omitempty"`
	Shard     string            `json:"shard,omitempty"`
	Runner    string            `json:"runner,omitempty"`
	CI        map[string]string `json:"ci,omitempty"`
}

// Run is the whole document: the report schema and the source of every encoder.
type Run struct {
	Schema string `json:"schema"`
	Meta
	Started   time.Time               `json:"started"`
	WallS     float64                 `json:"wall_s"`
	CPUS      float64                 `json:"cpu_s"`
	Selection Selection               `json:"selection"`
	Phases    map[string]*trace.Phase `json:"phases"`
	Packages  []Package               `json:"packages"`
	Cache     Cache                   `json:"cache"`
	Totals    Totals                  `json:"totals"`
	ExitCode  int                     `json:"exit_code"`

	TraceID     string       `json:"-"`
	SelectStart time.Time    `json:"-"`
	SelectEnd   time.Time    `json:"-"`
	Spans       []trace.Span `json:"-"`
}

// Finish sorts the packages and tests, then fills the cache counts and the totals.
func (r *Run) Finish() {
	r.Schema = Schema
	slices.SortFunc(r.Packages, func(a, b Package) int { return strings.Compare(a.Name, b.Name) })
	r.Cache, r.Totals = Cache{}, Totals{}
	for i := range r.Packages {
		p := &r.Packages[i]
		slices.SortFunc(p.Tests, func(a, b Test) int { return strings.Compare(a.Name, b.Name) })
		r.Totals.Packages++
		switch p.Outcome {
		case Pass:
			r.Totals.PackagesPass++
		case Fail:
			r.Totals.PackagesFail++
		case NoTests:
			r.Totals.PackagesNone++
		}
		if p.Outcome != NoTests {
			if p.Cached {
				r.Cache.Hits++
			} else {
				r.Cache.Misses++
			}
		}
		for _, t := range p.Tests {
			r.Totals.Tests++
			switch t.Outcome {
			case Pass:
				r.Totals.TestsPassed++
			case Fail:
				r.Totals.TestsFailed++
			case Skip:
				r.Totals.TestsSkipped++
			}
		}
	}
	if r.Selection.Total > 0 {
		r.Totals.SelectedShare = float64(r.Selection.Selected) / float64(r.Selection.Total)
	}
}

// JSON encodes the run as the indented report document.
func (r *Run) JSON() ([]byte, error) {
	raw, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}
