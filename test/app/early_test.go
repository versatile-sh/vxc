package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var timing = regexp.MustCompile(`[0-9]+(\.[0-9]+)?(ms|s)\b`)

func goShim(t *testing.T) func() string {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is required: ", err)
	}
	shim, log := t.TempDir(), filepath.Join(t.TempDir(), "go.log")
	script := "#!/bin/sh\nif [ \"$1\" = test ]; then echo \"$@\" >> " + log + "; fi\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() string {
		b, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return string(b)
	}
}

func compileLines(log string) []string {
	var out []string
	for line := range strings.SplitSeq(log, "\n") {
		if strings.HasPrefix(line, "test -c ") {
			out = append(out, line)
		}
	}
	return out
}

func TestColdAllRunCompilesTheWholePatternBeforeTheLoadFinishes(t *testing.T) {
	dir := repo(t)
	calls := goShim(t)
	cache := t.TempDir()
	if code, out, errOut := run(t, dir, "-all", "-cache", cache, "--", "-count=1"); code != 0 {
		t.Fatalf("cold run: code %d out %q err %q", code, out, errOut)
	}
	got := compileLines(calls())
	if len(got) != 1 || !strings.HasSuffix(got[0], " ./...") {
		t.Errorf("a cold -all run compiles the pattern in one go test -c, got %q", got)
	}
	if code, out, errOut := run(t, dir, "-all", "-cache", cache, "--", "-count=1"); code != 0 {
		t.Fatalf("warm run: code %d out %q err %q", code, out, errOut)
	}
	for _, line := range compileLines(calls()) {
		if strings.HasSuffix(line, " ./...") {
			t.Errorf("a run whose cache already holds results waits for the load and names its packages: %q", line)
		}
	}
	t.Setenv("VXTEST_EARLY", "off")
	if code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "--", "-count=1"); code != 0 {
		t.Fatalf("switched-off run: code %d out %q err %q", code, out, errOut)
	}
	for _, line := range compileLines(calls()) {
		if strings.HasSuffix(line, " ./...") {
			t.Errorf("VXTEST_EARLY=off still compiles the pattern: %q", line)
		}
	}
}

func TestEarlyCompileGivesTheSameRunAsTheLateOne(t *testing.T) {
	broken := map[string]string{"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {\n\tundefined()\n}\n"}
	clash := map[string]string{
		"x/util/util.go": "package util\n", "x/util/util_test.go": nameTest,
		"y/util/util.go": "package util\n", "y/util/util_test.go": nameTest,
	}
	failing := map[string]string{"c/c_test.go": "package c\n\nimport \"testing\"\n\nfunc TestC(t *testing.T) { t.Fatal(\"no\") }\n"}
	lonely := map[string]string{"nothing/nothing.go": "package nothing\n"}
	for name, extra := range map[string]map[string]string{"passing": nil, "a test that does not compile": broken, "packages sharing a name": clash, "a failing test": failing, "a package without tests": lonely} {
		t.Run(name, func(t *testing.T) {
			dir := repo(t)
			write(t, dir, extra)
			outcome := func(early string) (int, string, string) {
				t.Setenv("VXTEST_EARLY", early)
				code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "--", "-count=1")
				return code, timing.ReplaceAllString(out, "T"), timing.ReplaceAllString(errOut, "T")
			}
			wantCode, wantOut, wantErr := outcome("off")
			code, out, errOut := outcome("")
			if code != wantCode || out != wantOut || errOut != wantErr {
				t.Errorf("early compile changed the run:\nlate:  %d %q %q\nearly: %d %q %q", wantCode, wantOut, wantErr, code, out, errOut)
			}
		})
	}
}
