package app_test

import (
	"bytes"
	"errors"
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
