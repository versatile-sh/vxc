package app_test

import (
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var timing = regexp.MustCompile(`(?m)^vxtest: [0-9.]+s wall, .*\n`)

func TestARunPrintsOnStderrOnlyItsTimeAndWhatGoTestDoes(t *testing.T) {
	for _, build := range []string{"go", "scheduled"} {
		t.Run(build, func(t *testing.T) {
			files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n"}
			for _, p := range []string{"a", "b", "c", "d"} {
				files[p+"/"+p+".go"] = "package " + p + "\n\nconst N = 1\n"
				files[p+"/"+p+"_test.go"] = "package " + p + "\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {\n\tif N != 1 {\n\t\tt.Fatal(N)\n\t}\n}\n"
			}
			dir, cache := coverRepo(t, files), t.TempDir()
			t.Setenv("GOCACHE", t.TempDir())
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
			for _, step := range []struct{ name, file, body string }{
				{name: "first run"},
				{name: "again"},
				{name: "a test fails", file: "b/b.go", body: "package b\n\nconst N = 2\n"},
				{name: "a package does not build", file: "c/c.go", body: "package c\n\nconst N = missing\n"},
			} {
				if step.file != "" {
					write(t, dir, map[string]string{step.file: step.body})
				}
				cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
				cmd.Dir = dir
				var want strings.Builder
				cmd.Stderr = &want
				_ = cmd.Run()
				_, _, errOut := run(t, dir, "-all", "-build", build, "-vet-engine", "go", "-cache", cache, "./...")
				if got := timing.ReplaceAllString(errOut, ""); got != want.String() {
					t.Errorf("%s: stderr %q, go test %q", step.name, got, want.String())
				}
			}
		})
	}
}
