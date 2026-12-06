package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAFormatVxlintCannotPrintLeavesItsReportAlone(t *testing.T) {
	for _, c := range []struct{ name, config string }{
		{"v1", "linters:\n  disable-all: true\n  enable: [unused]\noutput:\n  formats:\n    - format: html\n      path: lint.html\n"},
		{"v2", "version: \"2\"\nlinters:\n  default: none\n  enable: [unused]\noutput:\n  formats:\n    html:\n      path: lint.html\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tc := loadErrorCase{Name: "html-" + c.name, File: ".golangci.yml", Config: c.config, Go: "package m\n\nvar a = 1\n"}
			code, stdout, stderr := runVxlintOnWith(t, tc, func(dir string) {
				if err := os.WriteFile(filepath.Join(dir, "lint.html"), []byte("previous report\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			})
			report, err := os.ReadFile("lint.html")
			if err != nil {
				t.Fatal(err)
			}
			if string(report) != "previous report\n" {
				t.Errorf("vxlint rewrote lint.html, a format it cannot print, to %q", report)
			}
			if code != 1 || !strings.Contains(stdout, "a.go:3:5: var a is unused (unused)") || !strings.Contains(stderr, "vxlint has no html format") {
				t.Errorf("vxlint exited %d with\n%s\n%s\nwant 1, the unused finding on stdout and the html note on stderr", code, stdout, stderr)
			}
		})
	}
}
