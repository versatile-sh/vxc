package app_test

import (
	"regexp"
	"testing"
)

var linkedNothing = regexp.MustCompile(`link [\d.]+s cpu \(0 run, \d+ cached\)`)

func TestRerunOfAnUnchangedTreeLinksNoTestBinary(t *testing.T) {
	for _, build := range []string{"go", "native"} {
		t.Run(build, func(t *testing.T) {
			env(t)
			dir := t.TempDir()
			write(t, dir, tracer)
			write(t, dir, map[string]string{"q/q.go": "package q\n", "q/q_test.go": "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n"})
			git(t, dir, "init", "-q", "-b", "main")
			cache := t.TempDir()
			args := []string{"-all", "-cache", cache, "-build", build}
			if code, out, errOut := run(t, dir, args...); code != 1 {
				t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
			}
			for pass := range 2 {
				code, out, errOut := run(t, dir, args...)
				if code != 1 || !linkedNothing.MatchString(errOut) {
					t.Fatalf("rerun %d must link no binary, the failing package's included: code %d out %q err %q", pass, code, out, errOut)
				}
			}
		})
	}
}
