package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackagesWithoutTestsAreBuiltAfterTheTestBinaries(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{
		"bare/bare.go":      "package bare\n",
		"deep/deep.go":      "package deep\n\nimport _ \"example.com/m/a\"\n",
		"deep/deep_test.go": "package deep\n\nimport \"testing\"\n\nfunc TestDeep(t *testing.T) {}\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "bare package")
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is required: ", err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	if code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "--", "-count=1"); code != 0 {
		t.Fatalf("run: code %d out %q err %q", code, out, errOut)
	}
	calls, _ := os.ReadFile(log)
	var builds []string
	for line := range strings.Lines(string(calls)) {
		if strings.HasPrefix(line, "test -c") || strings.HasPrefix(line, "build -buildmode=archive") {
			builds = append(builds, line)
		}
	}
	if len(builds) < 2 || !strings.HasPrefix(builds[0], "test -c") || !strings.HasPrefix(builds[len(builds)-1], "build -buildmode=archive") {
		t.Errorf("the build of packages without tests holds the go build lock first and delays every test binary: %q", builds)
	}
}
