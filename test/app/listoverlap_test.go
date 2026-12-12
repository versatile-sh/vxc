package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoverBuildNeverRunsTwoGoListsAtOnce(t *testing.T) {
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	logPath := filepath.Join(shim, "list.log")
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = list ]; then\n" +
		"  echo \"S $$\" >> '" + logPath + "'\n" +
		"  '" + real + "' \"$@\"; rc=$?\n" +
		"  echo \"E $$\" >> '" + logPath + "'\n" +
		"  exit $rc\n" +
		"fi\n" +
		"exec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := coverRepo(t, coverModule)
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	code, out, errOut := run(t, dir, "-all", "-build", "native", "-cache", t.TempDir(), "./...", "--", "-count=1", "-cover")
	if code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	open, started := 0, 0
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		switch l[0] {
		case 'S':
			open++
			started++
		case 'E':
			open--
		}
		if open > 1 {
			t.Fatalf("two go list runs overlapped:\n%s", raw)
		}
	}
	if started == 0 {
		t.Fatal("go list was never run through the shim")
	}
}
