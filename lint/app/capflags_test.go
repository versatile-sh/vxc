package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

const docSrc = "// Package m is a fixture.\npackage m\n\nfunc A() {}\n\nfunc B() {}\n\nfunc C() {}\n"

const initsSrc = "package m\n\nfunc init() {}\n\nfunc init() {}\n\nfunc init() {}\n"

func lintCapped(t *testing.T, src, config string, flags ...string) int {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "m.go": src}
	files[".vxlint.yml"] = "rules: {}\n"
	if config != "" {
		files[".golangci.yml"] = config
		delete(files, ".vxlint.yml")
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	_ = app.Lint(append(append([]string{"-delegate=false"}, flags...), dir), &out, &bytes.Buffer{})
	return strings.Count(out.String(), "m.go:")
}

func TestMaxIssuesPerLinterFlagCapsFindings(t *testing.T) {
	if got := lintCapped(t, docSrc, "", "-max-issues-per-linter", "2"); got != 2 {
		t.Fatalf("capped at 2: %d findings, want 2", got)
	}
	if got := lintCapped(t, docSrc, "", "-max-issues-per-linter", "0"); got != 3 {
		t.Fatalf("uncapped: %d findings, want 3", got)
	}
}

func TestMaxIssuesPerLinterFlagBeatsTheConfig(t *testing.T) {
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nissues:\n  max-issues-per-linter: 1\n"
	if got := lintCapped(t, initsSrc, cfg, "-max-issues-per-linter", "0"); got != 3 {
		t.Fatalf("flag 0 over config 1: %d findings, want 3", got)
	}
}

const initsConfig = "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n"

func TestMaxSameIssuesFlagCapsFindingsWithTheSameText(t *testing.T) {
	if got := lintCapped(t, initsSrc, initsConfig, "-max-same-issues", "2"); got != 2 {
		t.Fatalf("capped at 2: %d findings, want 2", got)
	}
	if got := lintCapped(t, initsSrc, initsConfig, "-max-same-issues", "0"); got != 3 {
		t.Fatalf("uncapped: %d findings, want 3", got)
	}
}

func TestMaxSameIssuesFlagBeatsTheConfig(t *testing.T) {
	cfg := initsConfig + "issues:\n  max-same-issues: 1\n"
	if got := lintCapped(t, initsSrc, cfg); got != 1 {
		t.Fatalf("config 1 alone: %d findings, want 1", got)
	}
	if got := lintCapped(t, initsSrc, cfg, "-max-same-issues", "0"); got != 3 {
		t.Fatalf("flag 0 over config 1: %d findings, want 3", got)
	}
}
