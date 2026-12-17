package app_test

import (
	"strings"
	"testing"
)

var transient = map[string]string{
	"go.mod":      "module example.com/t\n\ngo 1.22\n",
	"a/a.go":      "package a\n",
	"a/a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestA(t *testing.T) {\n\ttime.Sleep(800 * time.Millisecond)\n\tif err := os.WriteFile(\"scratch.tmp\", []byte(\"x\"), 0o600); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif err := os.Remove(\"scratch.tmp\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"b/b.go":      "package b\n\nimport _ \"example.com/t/a\"\n",
	"b/b_test.go": "package b\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestB(t *testing.T) { time.Sleep(2500 * time.Millisecond) }\n",
}

func TestATestThatWritesAndRemovesAFileInASourceFolderAfterTheBinaryOfItsDependentWasBuiltDoesNotRerunIt(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, transient)
	if code, out, errOut := run(t, dir, "-all", "-procs", "2"); code != 0 {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	code, out, errOut := run(t, dir, "-all", "-procs", "2")
	if code != 0 || strings.Count(out, "(cached)") != 2 || !strings.Contains(errOut, "(0 run, 2 cached)") {
		t.Fatalf("second run: code %d out %q err %q, want both packages from the result cache", code, out, errOut)
	}
}
