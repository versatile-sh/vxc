package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/config"
)

func TestMigrateJoinsThePerToolFilesIntoOneVxcYml(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{".git/HEAD": "", "go.mod": "module m\n\ngo 1.22\n", ".vxlint.yml": "rules:\n  layout: off\n", ".vxfmt.yml": "enable: [gofmt, goimports]\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"migrate", dir}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	want := "# yaml-language-server: $schema=" + config.SchemaURL + "\nlint:\n  rules:\n    layout: off\nfmt:\n  enable: [gofmt, goimports]\n"
	if out.String() != want {
		t.Fatalf("got\n%s\nwant\n%s", out.String(), want)
	}
	if code := run([]string{"migrate", "-write", dir}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("-write exit %d: %s", code, errOut.String())
	}
	if code := run([]string{"migrate", "-write", dir}, strings.NewReader(""), &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "use -force") {
		t.Fatalf("a second -write must ask for -force: exit %d %s", code, errOut.String())
	}
	s, err := config.LoadSuite(filepath.Join(dir, "vxc.yml"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Section("fmt", nil); !ok {
		t.Fatal("no fmt: section")
	}
}

func TestMigrateReadsAGolangciConfig(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module m\n\ngo 1.22\n", ".golangci.yml": "version: \"2\"\nformatters:\n  enable: [gofumpt]\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"migrate", dir}, strings.NewReader(""), &out, &errOut); code != 0 || !strings.Contains(out.String(), "fmt:\n") || !strings.Contains(out.String(), "gofumpt") {
		t.Fatalf("exit %d out %q err %q", code, out.String(), errOut.String())
	}
}
