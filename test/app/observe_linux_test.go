package app

import (
	"os/exec"
	"testing"
)

func TestWaitedChildrenCountsOnlyTheChildrenTheProcessWaitedFor(t *testing.T) {
	cases := map[string]bool{
		"true":                 false,
		"sleep 0; true":        true,
		"sleep 1 & exit 0":     false,
		"sleep 0 & wait; true": true,
		"/bin/true; /bin/true": true,
	}
	for script, wantChildren := range cases {
		cmd := exec.Command("sh", "-c", script)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		n, ok := waitedChildren(cmd.Process.Pid)
		_ = cmd.Wait()
		if !ok || (n > 0) != wantChildren {
			t.Errorf("%q: waited children counter %d (ok=%v), want children=%v", script, n, ok, wantChildren)
		}
	}
}
