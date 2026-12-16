package app_test

import (
	"bytes"
	"os/exec"
	"slices"
	"testing"
)

func TestFailuresOfPackagesWithoutTestFilesGoToTheStreamsGoTestUses(t *testing.T) {
	ok := map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
	}
	for name, files := range map[string]map[string]string{
		"a vet finding":    {"bare/b.go": "package bare\n\nimport \"fmt\"\n\nfunc B() { fmt.Printf(\"%d\\n\", \"x\") }\n"},
		"a compile error":  {"dep/d.go": "package dep\n\nfunc D() int { return \"x\" }\n", "uses/u.go": "package uses\n\nimport \"example.com/p/dep\"\n\nvar U = dep.D()\n"},
		"a setup failure":  {"bare/b.go": "package bare\n\nimport _ \"embed\"\n\n//go:embed gone.txt\nvar B string\n"},
		"nothing is wrong": {"bare/b.go": "package bare\n"},
	} {
		t.Run(name, func(t *testing.T) {
			for f, body := range ok {
				files[f] = body
			}
			dir := coverRepo(t, files)
			cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
			cmd.Dir = dir
			var out, errOut bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errOut
			_ = cmd.Run()
			for _, mode := range []string{"go", "native", "scheduled"} {
				freshVxtestCaches(t)
				code, gotOut, gotErr := run(t, dir, "-all", "-no-tui", "-vet-engine", "go", "-build", mode, "-cache", t.TempDir(), "./...")
				if code != cmd.ProcessState.ExitCode() {
					t.Errorf("-build %s: exit %d, go test exits %d", mode, code, cmd.ProcessState.ExitCode())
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
