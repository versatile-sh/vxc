package app_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

func TestACustomPluginLinterStopsTheRunWithAClearMessage(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n",
		"a.go":          "package m\n",
	})
	t.Setenv("PATH", t.TempDir())
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-no-cache", dir}, &out, &errOut)
	if err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("want a configuration error, got %v", err)
	}
	for _, want := range []string{"customlint", "custom plugin", "cannot load plugins"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message %q lacks %q", err, want)
		}
	}
}

func TestACustomPluginLinterRunsThroughGolangciLintThatLoadsIt(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n",
		"a.go":          "package m\n",
	})
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo 'golangci-lint has version 2.15.0 built with go1.27 from x'; exit 0;;\nesac\n" +
		"echo '{\"Issues\":[{\"FromLinter\":\"customlint\",\"Text\":\"plugin finding\",\"Pos\":{\"Filename\":\"a.go\",\"Line\":1,\"Column\":1}}]}'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-no-cache", dir}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("want findings, got %v: %s", err, errOut.String())
	}
	if !strings.Contains(out.String(), "plugin finding") {
		t.Fatalf("plugin finding not passed through: %q", out.String())
	}
}
