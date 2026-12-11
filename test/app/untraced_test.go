package app

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestADeniedTracerRunsTheTestAgainUntracedAndKeepsItsFailure(t *testing.T) {
	for _, tc := range []struct {
		script  string
		wantErr bool
		want    string
	}{
		{"echo ran", false, "ran\n"},
		{"echo boom; exit 1", true, "boom\n"},
	} {
		starts, denied := 0, 0
		newCmd := func() *exec.Cmd { starts++; return exec.Command("sh", "-c", tc.script) }
		deny := func(*exec.Cmd) error { denied++; return errUntraced }
		var out bytes.Buffer
		cmd, err := converted(inProcess, newCmd, "p", &out, deny, plainRun, noNote)
		if denied != 1 || starts != 2 || cmd.ProcessState == nil {
			t.Fatalf("%q: denied %d starts %d: the untraced rerun must follow the refusal once", tc.script, denied, starts)
		}
		if (err != nil) != tc.wantErr || !strings.HasPrefix(streamed(events(out.Bytes())), tc.want) {
			t.Fatalf("%q: err %v out %q: the failure of the untraced run must reach the caller", tc.script, err, out.String())
		}
	}
}

func streamed(evs []event) string {
	var b strings.Builder
	for _, e := range evs {
		if e.Action == "output" {
			b.WriteString(e.Output)
		}
	}
	return b.String()
}
