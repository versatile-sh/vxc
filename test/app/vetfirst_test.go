package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPackageThatFailedVetIsNotLinkedAgainUntilItsSourcesChange(t *testing.T) {
	eachVetEngine(t, vetFailureIsKept)
}

func vetFailureIsKept(t *testing.T, engine string) {
	t.Helper()
	dir := repo(t)
	write(t, dir, vetFailureFixture)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "vet failure fixture")
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte("#!/bin/sh\necho \"$@\" >> "+log+"\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	stored := t.TempDir()
	again := func(pkg string) (code int, out string, linked bool) {
		before, _ := os.ReadFile(log)
		code, out, errOut := run(t, dir, "-all", "-cache", stored, "./vetted", "./good")
		after, _ := os.ReadFile(log)
		for line := range strings.Lines(strings.TrimPrefix(string(after), string(before))) {
			linked = linked || strings.HasPrefix(line, "test -c") && strings.Contains(line, pkg)
		}
		return code, vetNormalize(out + errOut), linked
	}
	code, first, linked := again("vetted")
	if code == 0 || !linked || !strings.Contains(first, "v_test.go") {
		t.Fatalf("first run: code %d, linked %v\n%s", code, linked, first)
	}
	code, second, linked := again("vetted")
	if code == 0 || linked && engine == "vxlint" || vetLines(second) != vetLines(first) {
		t.Errorf("second run: code %d, linked %v, want the same failure without a link\n%s\nfirst:\n%s", code, linked, second, first)
	}
	write(t, dir, map[string]string{"vetted/v_test.go": "package vetted\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) { F() }\n"})
	if code, out, linked := again("vetted"); code != 0 || !linked {
		t.Errorf("after the fix: code %d, linked %v, want a link and a pass\n%s", code, linked, out)
	}
}
