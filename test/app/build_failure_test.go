package app_test

import (
	"os/exec"
	"regexp"
	"slices"
	"testing"
)

var buildFailureFixture = map[string]string{
	"p1/p1.go":      "package p1\n",
	"p1/p1_test.go": "package p1\n\nimport \"testing\"\n\nfunc TestP1(t *testing.T) { undefinedName() }\n",
	"p2/p2.go":      "package p2\n",
	"p2/p2_test.go": "package p2\n\nimport \"testing\"\n\nfunc TestP2(t *testing.T) {}\n",
	"p3/p3.go":      "package p3\n",
	"p3/p3_test.go": "package p3\n\nimport \"testing\"\n\nfunc TestP3(t *testing.T) { undefinedName() }\n",
}

var goTestTiming = regexp.MustCompile(`\t\d+\.\d+s\n`)

func TestBuildFailureLinesMatchGoTest(t *testing.T) {
	dir := repo(t)
	write(t, dir, buildFailureFixture)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "build failure fixture")
	for _, patterns := range [][]string{{"./p1", "./p2"}, {"./p2", "./p3"}, {"./p1", "./p2", "./p3"}, {"./p1"}} {
		for _, extra := range [][]string{nil, {"-p", "1"}} {
			cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test", "-count=1"}, extra, patterns)...)
			cmd.Dir = dir
			want, _ := cmd.Output()
			_, got, errOut := run(t, dir, slices.Concat([]string{"-all"}, patterns, []string{"--", "-count=1"}, extra)...)
			if w, g := goTestTiming.ReplaceAllString(string(want), "T\n"), goTestTiming.ReplaceAllString(got, "T\n"); w != g {
				t.Errorf("%v %v: go test printed\n%s\nvxtest printed\n%s\nstderr %q", patterns, extra, w, g, errOut)
			}
		}
	}
}
