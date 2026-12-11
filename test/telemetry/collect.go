package telemetry

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
)

type event struct {
	Time    time.Time
	Action  string
	Test    string
	Output  string
	Elapsed float64
}

// ParseEvents reads a test2json stream and returns the package outcome and time, its tests (a failed or skipped one carries
// its output) and the package's own output lines.
func ParseEvents(stream []byte) (outcome string, elapsed float64, tests []Test, output string) {
	var pkgOut strings.Builder
	outs := map[string]*strings.Builder{}
	index := map[string]int{}
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		var e event
		if len(line) == 0 || json.Unmarshal(line, &e) != nil || e.Action == "" {
			continue
		}
		switch e.Action {
		case "build-output":
			pkgOut.WriteString(e.Output)
		case "output":
			if e.Test == "" {
				pkgOut.WriteString(e.Output)
				continue
			}
			b := outs[e.Test]
			if b == nil {
				b = &strings.Builder{}
				outs[e.Test] = b
			}
			b.WriteString(e.Output)
		case "pass", "fail", "skip":
			if e.Test == "" {
				outcome, elapsed = e.Action, e.Elapsed
				continue
			}
			if _, seen := index[e.Test]; seen {
				continue
			}
			index[e.Test] = len(tests)
			tests = append(tests, Test{Name: e.Test, Outcome: e.Action, Elapsed: e.Elapsed, End: e.Time})
		}
	}
	for i := range tests {
		if b := outs[tests[i].Name]; b != nil && tests[i].Outcome != Pass {
			tests[i].Output = b.String()
		}
	}
	return outcome, elapsed, tests, pkgOut.String()
}
