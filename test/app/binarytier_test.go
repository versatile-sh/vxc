package app_test

import (
	"strings"
	"testing"
)

func TestAnEditThatLeavesTheCompiledCodeAloneReplaysTheDependentsResults(t *testing.T) {
	for _, build := range []string{"go", "native"} {
		t.Run(build, func(t *testing.T) {
			env(t)
			dir := t.TempDir()
			write(t, dir, map[string]string{
				"go.mod":      "module example.com/b\n\ngo 1.22\n",
				"d/d.go":      "package d\n\nfunc V() int { return 1 }\n",
				"u/u.go":      "package u\n\nimport \"example.com/b/d\"\n\nfunc W() int { return d.V() }\n",
				"u/u_test.go": "package u\n\nimport \"testing\"\n\nfunc TestW(t *testing.T) {\n\tif W() != 1 {\n\t\tt.Fatal(W())\n\t}\n}\n",
			})
			git(t, dir, "init", "-q", "-b", "main")
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "base")
			args := []string{"-all", "-build", build, "-cache", t.TempDir(), "./u"}
			if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
				t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
			}
			write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 1 }\n\n// an edit the compiler never sees\n"})
			code, out, errOut := run(t, dir, args...)
			if code != 0 || !strings.Contains(out, "ok  \texample.com/b/u\t(cached)") {
				t.Fatalf("a comment in a dependency must replay the dependent's result: code %d out %q err %q", code, out, errOut)
			}
			if code, out, errOut = run(t, dir, args...); code != 0 || !strings.Contains(out, "ok  \texample.com/b/u\t(cached)") {
				t.Fatalf("the replay must hit the source key the next run: code %d out %q err %q", code, out, errOut)
			}
			write(t, dir, map[string]string{"d/d.go": "package d\n\nfunc V() int { return 2 }\n"})
			code, out, errOut = run(t, dir, args...)
			if code != 1 || strings.Contains(out, "(cached)") || !strings.Contains(out, "FAIL\texample.com/b/u") {
				t.Fatalf("a changed dependency must rerun the dependent: code %d out %q err %q", code, out, errOut)
			}
		})
	}
}
