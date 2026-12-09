package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func lintWithGolangci(t *testing.T, version, run string) (string, error) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = --version ]; then echo 'golangci-lint has version " + version + " built with go1.27'; exit 0; fi\n" + run
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	dir := module(t)
	config := "version: \"2\"\nlinters:\n  default: none\n  enable: [customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n"
	if strings.HasPrefix(version, "1.") {
		config = "linters:\n  disable-all: true\n  enable: [customlint]\nlinters-settings:\n  custom:\n    customlint:\n      path: x.so\n"
	}
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": config})
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	err := app.Tool{}.Lint([]string{"-no-cache", "-config", ".golangci.yml", "./..."}, &out, &errOut)
	return errOut.String(), err
}

const versionWarning = "is on the PATH, not 2.15.0, the version vxlint matches; the findings of customlint"

func TestDelegateWarnsWhenGolangciLintIsNotThePinnedVersion(t *testing.T) {
	for _, c := range []struct {
		version string
		warns   bool
	}{
		{"2.15.0", false},
		{"v2.15.0-custom-gcl-AbC_9", false},
		{"2.15", true},
		{"v2.15.0-rc.1", true},
		{"2.14.1", true},
		{"2.16.0", true},
		{"1.64.8", true},
	} {
		t.Run(c.version, func(t *testing.T) {
			stderr, err := lintWithGolangci(t, c.version, "echo '{\"Issues\":[]}'\n")
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, stderr)
			}
			warned := strings.Contains(stderr, "vxlint: golangci-lint "+strings.TrimPrefix(c.version, "v")+" "+versionWarning)
			if warned != c.warns {
				t.Fatalf("warned = %v, want %v; stderr %s", warned, c.warns, stderr)
			}
		})
	}
}

func TestDelegateWarnsOnTheVersionWhenGolangciLintFails(t *testing.T) {
	for _, c := range []struct{ name, run string }{
		{"config error", "echo 'Error: unknown linters: customlint' >&2; exit 3\n"},
		{"crash", "echo 'panic' >&2; exit 4\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			stderr, err := lintWithGolangci(t, "2.14.1", c.run)
			if err == nil || !vxlinttest.Failed(err) {
				t.Fatalf("err = %v, want a failure; stderr %s", err, stderr)
			}
			if !strings.Contains(stderr, "vxlint: golangci-lint 2.14.1 "+versionWarning) {
				t.Fatalf("stderr lacks the version warning: %s", stderr)
			}
		})
	}
}
