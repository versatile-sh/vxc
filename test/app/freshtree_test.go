package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreshRunDoesNotSnapshotTheGitTreeForResultKeys(t *testing.T) {
	env(t)
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal("git is required: ", err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "git.log")
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, spawner)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("VXTEST_SPAWNTRACE", "off")
	calls := func() string {
		b, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return string(b)
	}
	cache := t.TempDir()
	if code, out, errOut := run(t, dir, "-all", "-cache", cache, "--", "-count=1"); code != 0 {
		t.Fatalf("fresh run: code %d out %q err %q", code, out, errOut)
	}
	if got := calls(); strings.Contains(got, "ls-tree") {
		t.Errorf("a -count=1 run reads and writes no result, so it must not snapshot the git tree for result keys: %q", got)
	}
	if code, out, errOut := run(t, dir, "-all", "-cache", cache); code != 0 {
		t.Fatalf("cached run: code %d out %q err %q", code, out, errOut)
	}
	if got := calls(); !strings.Contains(got, "ls-tree") {
		t.Errorf("a run that keeps results must snapshot the git tree for a package that starts processes: %q", got)
	}
}

func TestAllRunDoesNotForkGitForTheRepositoryRoot(t *testing.T) {
	env(t)
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal("git is required: ", err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "git.log")
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, spawner)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	if code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "--", "-count=1"); code != 0 {
		t.Fatalf("run: code %d out %q err %q", code, out, errOut)
	}
	b, _ := os.ReadFile(log)
	if got := string(b); strings.Contains(got, "--show-toplevel") {
		t.Errorf("a -all run finds the repository root by walking up to .git, not by running git: %q", got)
	}
}
