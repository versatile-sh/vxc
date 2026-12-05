package app

import (
	"time"

	"github.com/versatile-sh/vxc/kit/port"
)

// PeerTypecheck is the peer typecheck of a typed run that needs export data, narrowed when hinted and the hints allow it.
func PeerTypecheck(patterns []string, found []port.Finding, broken []string, hinted bool) ([]port.Finding, []string, error) {
	return peer{root: ".", modRoot: ".", typed: true, found: found, hinted: hinted}.typecheck("", patterns, true, broken)
}

// WholeTypecheck is the same typecheck from one export listing of every pattern, never narrowed.
func WholeTypecheck(patterns []string, found []port.Finding) ([]port.Finding, []string, error) {
	p := peer{root: ".", modRoot: ".", typed: true, found: found}
	out, dir, err := p.list(patterns, true)
	if err != nil {
		return nil, nil, err
	}
	issues, logged, _, err := p.judge(decodeListed(out), dir, true)
	return issues, logged, err
}

// FileParses is the number of Go files the typecheck has parsed since the process started.
func FileParses() int64 { return fileParses.Load() }

// FileReads is the number of Go files the typecheck has read through its memo since the process started.
func FileReads() int64 { return fileReads.Load() }

// SetMemoClock makes the typecheck memo read the time from now until the test ends.
func SetMemoClock(t interface{ Cleanup(func()) }, now func() time.Time) {
	old := memoClock
	memoClock = now
	t.Cleanup(func() { memoClock = old })
}
