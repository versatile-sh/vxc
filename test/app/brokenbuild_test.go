package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var brokenDependencyFixture = map[string]string{
	"d/d.go":        "package d\n\nvar X = undefinedName\n",
	"p1/p1.go":      "package p1\n\nimport \"example.com/m/d\"\n\nvar Y = d.X\n",
	"p1/p1_test.go": "package p1\n\nimport \"testing\"\n\nfunc TestP1(t *testing.T) {}\n",
	"p2/p2.go":      "package p2\n",
	"p2/p2_test.go": "package p2\n\nimport \"testing\"\n\nfunc TestP2(t *testing.T) {}\n",
	"p3/p3.go":      "package p3\n",
	"p3/p3_test.go": "package p3\n\nimport \"testing\"\n\nfunc TestP3(t *testing.T) { undefinedName() }\n",
	"p4/p4.go":      "package p4\n\nimport \"example.com/m/d\"\n\nvar Z = d.X\n",
	"p4/p4_test.go": "package p4\n\nimport \"testing\"\n\nfunc TestP4(t *testing.T) {}\n",
}

func TestBrokenDependencyFailsWithoutOneBuildPerPackage(t *testing.T) {
	dir := repo(t)
	write(t, dir, brokenDependencyFixture)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "broken dependency fixture")
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is required: ", err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	patterns := []string{"./p1", "./p2", "./p3", "./p4"}
	cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1"}, patterns)...)
	cmd.Dir = dir
	want, _ := cmd.Output()
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, got, errOut := run(t, dir, slices.Concat([]string{"-all"}, patterns, []string{"--", "-count=1"})...)
	if w, g := goTestTiming.ReplaceAllString(string(want), "T\n"), goTestTiming.ReplaceAllString(got, "T\n"); w != g {
		t.Errorf("go test printed\n%s\nvxtest printed\n%s\nstderr %q", w, g, errOut)
	}
	calls, _ := os.ReadFile(log)
	var retried []string
	for line := range strings.Lines(string(calls)) {
		if strings.HasPrefix(line, "test -c") && strings.Contains(line, "/r") {
			retried = append(retried, line)
		}
	}
	if len(retried) > 1 {
		t.Errorf("packages behind a package go reported broken must not each be built again alone: %q", retried)
	}
}
