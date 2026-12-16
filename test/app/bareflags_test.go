package app_test

import (
	"bytes"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestEveryGoTestFlagReachesPackagesWithoutTestFilesAsGoTestTakesIt(t *testing.T) {
	dir := coverRepo(t, map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"bare/b.go":   "package bare\n",
		"cmd/main.go": "package main\n\nfunc main() {}\n",
		"tag/t.go":    "package tag\n",
		"tag/only.go": "//go:build extra\n\npackage tag\n\nimport \"fmt\"\n\nfunc T() { fmt.Printf(\"%d\\n\", \"x\") }\n",
	})
	for _, c := range []struct {
		flags   []string
		goflags string
		fails   bool
	}{
		{flags: []string{"-vet=off"}},
		{flags: []string{"-vet=printf,bools"}},
		{flags: []string{"-vet=all"}},
		{flags: []string{"-vet", "off"}},
		{goflags: "-vet=off"},
		{flags: []string{"-tags=extra"}, fails: true},
		{flags: []string{"-tags=extra", "-vet=off"}},
		{flags: []string{"-tags=extra"}, goflags: "-vet=off"},
		{flags: []string{"-count=1", "-short", "-run=TestA", "-skip=TestB", "-timeout=1m", "-parallel=2", "-cpu=1", "-p=2", "-shuffle=off"}},
		{flags: []string{"-bench=.", "-benchtime=1x", "-benchmem"}},
	} {
		t.Run(c.goflags+" "+strings.Join(c.flags, " "), func(t *testing.T) {
			t.Setenv("GOFLAGS", c.goflags)
			cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test"}, c.flags, []string{"./bare", "./cmd", "./tag"})...)
			cmd.Dir = dir
			var out, errOut bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errOut
			if err := cmd.Run(); (err != nil) != c.fails {
				t.Fatalf("go test: %v, so the case proves nothing\n%s%s", err, out.String(), errOut.String())
			}
			for _, mode := range []string{"go", "native", "scheduled"} {
				freshVxtestCaches(t)
				args := slices.Concat([]string{"-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", t.TempDir(), "./bare", "./cmd", "./tag", "--"}, c.flags)
				code, gotOut, gotErr := run(t, dir, args...)
				if code != cmd.ProcessState.ExitCode() {
					t.Errorf("-build %s: exit %d, go test exits %d\n%s%s", mode, code, cmd.ProcessState.ExitCode(), gotOut, gotErr)
				}
				if got, want := verdictLines(t, gotOut, false), verdictLines(t, out.String(), false); !slices.Equal(got, want) {
					t.Errorf("-build %s, stdout:\n%q\ngo test:\n%q", mode, got, want)
				}
				if got, want := verdictLines(t, gotErr, false), verdictLines(t, errOut.String(), false); !slices.Equal(got, want) {
					t.Errorf("-build %s, stderr:\n%q\ngo test:\n%q", mode, got, want)
				}
			}
		})
	}
}
