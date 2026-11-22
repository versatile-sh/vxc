package port

import (
	"fmt"
	"sort"
)

// Severity is how a finding counts: an Error fails the run, a Warn is reported only.
type Severity uint8

const (
	// Error is the default severity; a run with an Error finding exits 1.
	Error Severity = iota
	// Warn is reported but does not fail the run.
	Warn
)

// String returns "error" or "warning".
func (s Severity) String() string {
	if s == Warn {
		return "warning"
	}
	return "error"
}

// String renders a finding as file:line:col: message, the format golangci-lint and vlint print.
func (f Finding) String() string {
	return fmt.Sprintf("%s: %s", f.Pos, f.Message)
}

// SortFindings orders findings by file, line, column, rule and message, so the output never depends on scheduling.
func SortFindings(fs []Finding) {
	sort.Slice(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		switch {
		case a.Pos.Filename != b.Pos.Filename:
			return a.Pos.Filename < b.Pos.Filename
		case a.Pos.Line != b.Pos.Line:
			return a.Pos.Line < b.Pos.Line
		case a.Pos.Column != b.Pos.Column:
			return a.Pos.Column < b.Pos.Column
		case a.Rule != b.Rule:
			return a.Rule < b.Rule
		default:
			return a.Message < b.Message
		}
	})
}

// UniqByLine keeps one finding per file and line, the way golangci-lint's issues.uniq-by-line does: the finding of the
// rule that sorts first wins, and the sorted order of fs is kept.
func UniqByLine(fs []Finding) []Finding {
	type key struct {
		file string
		line int
	}
	best := map[key]int{}
	for i, f := range fs {
		k := key{f.Pos.Filename, f.Pos.Line}
		if j, ok := best[k]; !ok || f.Rule < fs[j].Rule {
			best[k] = i
		}
	}
	out := fs[:0:0]
	for i, f := range fs {
		if best[key{f.Pos.Filename, f.Pos.Line}] == i {
			out = append(out, f)
		}
	}
	return out
}
