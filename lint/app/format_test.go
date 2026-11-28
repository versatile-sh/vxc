package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/app"
)

const formatterConfig = "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: [gofmt, goimports]\n"

func fakeGolangci(t *testing.T) (marker string) {
	t.Helper()
	bin := t.TempDir()
	marker = filepath.Join(bin, "started")
	script := "#!/bin/sh\necho started > '" + marker + "'\nexit 3\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return marker
}

func TestNativeFormattersStartNoGolangciLintChild(t *testing.T) {
	marker := fakeGolangci(t)
	dir := module(t)
	write(t, dir, map[string]string{".golangci.yml": formatterConfig})
	var asked []string
	tool := app.Tool{Format: func(root, config, name, generated string) ([]port.Finding, error) {
		asked = append(asked, name)
		f := port.Finding{Rule: name, Message: "File is not properly formatted"}
		f.Pos.Filename, f.Pos.Line, f.Pos.Column = filepath.Join(root, "m.go"), 7, 1
		return []port.Finding{f}, nil
	}}
	var out, errOut bytes.Buffer
	err := tool.Lint([]string{dir}, &out, &errOut)
	if failed(err) {
		t.Fatalf("%v: %s", err, errOut.String())
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("a config enabling only gofmt and goimports started a golangci-lint child")
	}
	if strings.Join(asked, ",") != "gofmt,goimports" {
		t.Fatalf("native formatters asked for %v", asked)
	}
	if !strings.Contains(out.String(), "m.go:7:1: File is not properly formatted") || strings.Contains(errOut.String(), "delegated to golangci-lint") {
		t.Fatalf("stdout %q stderr %q", out.String(), errOut.String())
	}
}

func TestFormattersStayDelegatedWithoutANativeFormatter(t *testing.T) {
	marker := fakeGolangci(t)
	dir := module(t)
	write(t, dir, map[string]string{".golangci.yml": formatterConfig})
	var out, errOut bytes.Buffer
	_ = app.Tool{}.Lint([]string{dir}, &out, &errOut)
	if _, err := os.Stat(marker); err != nil && !strings.Contains(errOut.String(), "gofmt, goimports") {
		t.Fatalf("formatters were not delegated: %s", errOut.String())
	}
}
