package app_test

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/spawntrace"
)

var beside = map[string]string{
	"go.mod":      "module example.com/c\n\ngo 1.22\n",
	"a/a.go":      "package a\n",
	"a/a_test.go": "package a\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestList(t *testing.T) {\n\ttime.Sleep(300 * time.Millisecond)\n\tif err := exec.Command(\"ls\", \"../b\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"b/b.go":      "package b\n",
	"b/b_test.go": "package b\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestScratch(t *testing.T) {\n\tif err := os.WriteFile(\"scratch.tmp\", nil, 0o600); err != nil {\n\t\tt.Fatal(err)\n\t}\n\ttime.Sleep(2 * time.Second)\n\tif err := os.Remove(\"scratch.tmp\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
}

func TestAResultReadingTheDirectoryOfAConcurrentTestIsStoredOnceItHasFinished(t *testing.T) {
	env(t)
	if _, err := spawntrace.Run(exec.Command("true"), nil); testing.Short() || errors.Is(err, spawntrace.ErrUnsupported) {
		t.Skip("ptrace unavailable here")
	}
	dir := t.TempDir()
	write(t, dir, beside)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	const a = "ok  \texample.com/c/a\t(cached)"
	oracle := func() string {
		cmd := exec.CommandContext(t.Context(), "go", "test", "-p", "2", "./...")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go test: %v\n%s", err, out)
		}
		return string(out)
	}
	oracle()
	if out := oracle(); !strings.Contains(out, a) {
		t.Fatalf("go test must serve the spawner from its cache: %q", out)
	}
	args := []string{"-all", "-cache", t.TempDir(), "-procs", "2"}
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	if code, out, errOut := run(t, dir, args...); code != 0 || !strings.Contains(out, a) {
		t.Fatalf("the spawner read the directory of a test that ran beside it: it must be cached like go test does: code %d out %q err %q", code, out, errOut)
	}
}
