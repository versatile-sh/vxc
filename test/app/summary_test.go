package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/trace"
)

func TestTheRunSummaryCountsOnlyTheCPUOfItsOwnRun(t *testing.T) {
	dir := repo(t)
	burn := exec.CommandContext(t.Context(), "sh", "-c", "i=0; while [ $i -lt 400000 ]; do i=$((i+1)); done")
	if err := burn.Run(); err != nil {
		t.Fatal(err)
	}
	burned := (burn.ProcessState.UserTime() + burn.ProcessState.SystemTime()).Seconds()
	tf := filepath.Join(t.TempDir(), "trace.json")
	if code, _, errOut := run(t, dir, "-all", "-dry-run", "-trace", tf); code != 0 {
		t.Fatalf("code %d: %s", code, errOut)
	}
	raw, err := os.ReadFile(tf)
	if err != nil {
		t.Fatal(err)
	}
	var tr trace.Trace
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	if tr.CPU >= burned {
		t.Fatalf("a dry run counted %.2fs CPU, at least the %.2fs of a process that ended before it started", tr.CPU, burned)
	}
}
