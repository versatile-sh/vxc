package build

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const belowHelper = "VXTEST_BELOW_HELPER"

func TestWhatBuildsRunsBelowTheTestsAndTestsKeepTheirPriority(t *testing.T) {
	if os.Getenv(belowHelper) != "" {
		said := func(start func(*exec.Cmd) error) string {
			var out bytes.Buffer
			cmd := exec.CommandContext(t.Context(), "sh", "-c", "sh -c nice")
			cmd.Stdout = &out
			if err := start(cmd); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			return strings.TrimSpace(out.String())
		}
		for range 3 {
			fmt.Printf("built at %s, tested at %s\n", said(func(c *exec.Cmd) error { return Below(c, c.Start) }), said((*exec.Cmd).Start))
		}
		return
	}
	out, err := exec.CommandContext(t.Context(), "nice").Output()
	if err != nil {
		t.Fatal(err)
	}
	own, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	for _, more := range []int{0, 3, 19} {
		cmd := exec.CommandContext(t.Context(), "nice", "-n", strconv.Itoa(more), os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), belowHelper+"=1")
		got, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, got)
		}
		test := min(19, own+more)
		if line := fmt.Sprintf("built at %d, tested at %d\n", min(19, test+10), test); strings.Count(string(got), line) != 3 {
			t.Errorf("vxtest at %d: want three times %q in\n%s", test, line, got)
		}
	}
}

func TestACompilerIsStartedBelowTheTests(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "compile"), []byte("#!/bin/sh\necho at $(nice)\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "nice").Output()
	if err != nil {
		t.Fatal(err)
	}
	own, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	err = compiler{tools: dir, work: dir, env: os.Environ()}.run(t.Context(), "p", "compile", nil)
	if want := fmt.Sprintf("at %d\n", min(19, own+10)); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%v, want %q", err, want)
	}
}
