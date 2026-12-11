package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAColdRunNeverBuildsOrRunsTheTest2jsonTool(t *testing.T) {
	dir := repo(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shims, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	shim := "#!/bin/sh\necho \"$@\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shims, "go"), []byte(shim), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shims+string(os.PathListSeparator)+os.Getenv("PATH"))
	code, out, errOut := run(t, dir, "-all", "--", "-json", "-count=1")
	if code != 0 || !strings.Contains(out, `"Action":"pass","Package":"example.com/m/a"`) {
		t.Fatalf("code %d\n%s\n%s", code, out, errOut)
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(calls), "test2json") {
		t.Fatalf("a cold run must convert in process, but go was called:\n%s", calls)
	}
}
