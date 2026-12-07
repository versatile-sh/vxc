package optionparity

import (
	"strings"
	"testing"
)

func TestJudgeWaivesOnlyTheNamedSideAndField(t *testing.T) {
	stderr := Difference{Side: RecordedFile, Field: FieldStderr, Got: "vx warning\n"}
	w := &Waiver{Linter: "l", Scenario: "s", Scope: map[string]string{"@recorded/stderr": stderr.Pin()}, Reason: "#1407: r"}
	cases := []struct {
		name  string
		diffs []Difference
		want  string
	}{
		{"the waived field alone", []Difference{stderr}, ""},
		{"stdout as well", []Difference{stderr, {Side: RecordedFile, Field: FieldStdout, Got: "x\n"}}, "@recorded/stdout, which known.txt does not waive"},
		{"the exit code as well", []Difference{stderr, {Side: RecordedFile, Field: FieldExit, Got: "3"}}, "@recorded/exit, which known.txt does not waive"},
		{"the other side", []Difference{{Side: BaseFile, Field: FieldStderr, Got: "vx warning\n"}}, "@base/stderr, which known.txt does not waive"},
		{"delegation as well", []Difference{stderr, {Side: RecordedFile, Field: FieldDelegated, Got: "golangci-lint run\n"}}, "@recorded/delegated, which known.txt does not waive"},
		{"other stderr bytes", []Difference{{Side: RecordedFile, Field: FieldStderr, Got: "another warning\n"}}, "differs otherwise than known.txt pins"},
		{"no difference left", nil, "now matches golangci-lint"},
	}
	for _, c := range cases {
		got := strings.Join(Judge(c.diffs, w), "\n")
		switch {
		case c.want == "" && got != "":
			t.Errorf("%s: %s", c.name, got)
		case c.want != "" && !strings.Contains(got, c.want):
			t.Errorf("%s: got %q, want it to say %q", c.name, got, c.want)
		}
	}
	if got := Judge([]Difference{stderr}, nil); len(got) != 1 {
		t.Errorf("a difference with no waiver: %q", got)
	}
}

func TestEveryWaiverNamesItsScope(t *testing.T) {
	ws, err := ReadWaivers("known.txt")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, w := range ws {
		id := w.Linter + "/" + w.Scenario
		if seen[id] {
			t.Errorf("known.txt lists %s twice", id)
		}
		seen[id] = true
		for key, pin := range w.Scope {
			if pin == "" && !strings.HasSuffix(key, "/"+FieldDelegated) {
				t.Errorf("%s: %s is not pinned to what vxlint prints", id, key)
			}
		}
	}
}
