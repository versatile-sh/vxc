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
		cmd, err := converted(toolConv(exec.Command("cat")), newCmd, "p", false, false, &out, deny, plainRun, noNote)
		if denied != 1 || starts != 2 || cmd.ProcessState == nil {
			t.Fatalf("%q: denied %d starts %d: the untraced rerun must follow the refusal once", tc.script, denied, starts)
		}
		if (err != nil) != tc.wantErr || !strings.HasPrefix(out.String(), tc.want) {
			t.Fatalf("%q: err %v out %q: the failure of the untraced run must reach the caller", tc.script, err, out.String())
		}
	}
}
