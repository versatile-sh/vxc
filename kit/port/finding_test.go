package port

import (
	"go/token"
	"testing"
)

func TestUniqByLineKeepsTheFirstRuleOfEachLine(t *testing.T) {
	at := func(file string, line, col int, rule string) Finding {
		return Finding{Pos: token.Position{Filename: file, Line: line, Column: col}, Rule: rule}
	}
	in := []Finding{at("a.go", 5, 6, "no-init"), at("a.go", 5, 15, "forbid-call"), at("a.go", 6, 1, "no-init"), at("b.go", 5, 1, "no-init")}
	got := UniqByLine(in)
	want := []Finding{in[1], in[2], in[3]}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("finding %d = %v, want %v", i, got[i], want[i])
		}
	}
}
