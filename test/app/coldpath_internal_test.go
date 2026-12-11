package app

import (
	"fmt"
	"strings"
	"testing"
)

func TestTestOutcomesReadOnlyThePassFailAndSkipLinesOfTests(t *testing.T) {
	var stream strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&stream, `{"Time":"2026-12-11T10:00:00Z","Action":"output","Package":"p","Test":"TestA","Output":"line %d \"Action\":\"pass\"\n"}`+"\n", i)
	}
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"pass","Package":"p","Test":"TestA","Elapsed":0.25}` + "\n")
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"skip","Package":"p","Test":"TestB","Elapsed":0}` + "\n")
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"fail","Package":"p","Test":"TestC","Elapsed":1.5}` + "\n")
	stream.WriteString(`{"Time":"2026-12-11T10:00:00Z","Action":"pass","Package":"p","Elapsed":2}` + "\n")
	b := []byte(stream.String())
	got := testOutcomes(b)
	if len(got) != 3 || got[0].Test != "TestA" || got[0].Action != "pass" || got[0].Elapsed != 0.25 || got[1].Action != "skip" || got[2].Action != "fail" {
		t.Fatalf("outcomes %+v, want pass TestA, skip TestB, fail TestC", got)
	}
	if allocs := testing.AllocsPerRun(5, func() { testOutcomes(b) }); allocs > 400 {
		t.Errorf("reading outcomes took %.0f allocations for 2000 output lines, want output lines skipped undecoded", allocs)
	}
}
