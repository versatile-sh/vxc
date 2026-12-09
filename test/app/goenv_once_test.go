package app_test

import (
	"os"
	"strings"
	"testing"
)

func TestARunStartsOneGoEnvProcess(t *testing.T) {
	env(t)
	dir := repo(t)
	calls := goSpy(t)
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir())
	if code != 0 || !strings.Contains(out, "ok  \t") {
		t.Fatalf("run: code %d out %q err %q", code, out, errOut)
	}
	b, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	var envs []string
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(line, "env ") {
			envs = append(envs, line)
		}
	}
	if len(envs) != 1 {
		t.Fatalf("go env started %d times, want once: %q", len(envs), envs)
	}
}
