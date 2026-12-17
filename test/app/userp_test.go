package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheLimitOfTheUserReachesTheBuildOfGo(t *testing.T) {
	dir := coverRepo(t, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { t.Fatal(\"broken\") }\n",
	})
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	calls := filepath.Join(shim, "calls")
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte("#!/bin/sh\necho \"$*\" >> '"+calls+"'\nexec '"+real+"' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	for p, want := range map[string]string{"3": " -p=3 ", "1": " -p=1 ", "": " "} {
		freshVxtestCaches(t)
		if err := os.WriteFile(calls, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		var limit []string
		if p != "" {
			limit = []string{"-p=" + p}
		}
		code, out, errOut := run(t, dir, append([]string{"-all", "-build", "go"}, append([]string{"-cache", t.TempDir(), "./...", "--", "-count=1"}, limit...)...)...)
		log, err := os.ReadFile(calls)
		if err != nil {
			t.Fatal(err)
		}
		if code != 1 || !strings.Contains(out, "ok  \texample.com/m/a") || !strings.Contains(out, "FAIL\texample.com/m/b") || !strings.Contains(string(log), want) || strings.Contains(string(log), " -p=") != (p != "") {
			t.Errorf("-p=%s: code %d, want %q among\n%s\n%s%s", p, code, want, log, out, errOut)
		}
	}
}
