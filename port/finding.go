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
