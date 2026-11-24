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
	want := []Finding{in[1], in[2], in[3]}
	got := UniqByLine(in)
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("finding %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestCompareFindingsOrdersByFileLineColumnRuleAndMessage(t *testing.T) {
	at := func(file string, line, col int, rule, msg string) Finding {
		return Finding{Pos: token.Position{Filename: file, Line: line, Column: col}, Rule: rule, Message: msg}
	}
	ordered := []Finding{at("a.go", 1, 1, "a", "a"), at("a.go", 1, 1, "a", "b"), at("a.go", 1, 1, "b", "a"), at("a.go", 1, 2, "a", "a"), at("a.go", 2, 1, "a", "a"), at("b.go", 1, 1, "a", "a")}
	for i := range ordered {
		for j := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := CompareFindings(&ordered[i], &ordered[j]); got != want {
				t.Errorf("CompareFindings(%d, %d) = %d, want %d", i, j, got, want)
			}
		}
	}
}

func TestCapSameTextKeepsTheFirstNOfEachMessage(t *testing.T) {
	var fs []Finding
	for i := 1; i <= 5; i++ {
		fs = append(fs, Finding{Pos: token.Position{Filename: "a.go", Line: i}, Message: "same"}, Finding{Pos: token.Position{Filename: "b.go", Line: i}, Message: "other"})
	}
	got := CapSameText(fs, 2)
	if len(got) != 4 || got[0].Pos.Line != 1 || got[2].Pos.Line != 2 {
		t.Fatalf("got %v", got)
	}
}
