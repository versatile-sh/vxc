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

func lintWithPatch(t *testing.T, patch string, extra ...string) (string, error) {
	t.Helper()
	dir := module(t)
	if err := os.WriteFile(filepath.Join(dir, "change.patch"), []byte(patch), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var out bytes.Buffer
	err := app.Lint(append(append([]string{"-new-from-patch", "change.patch"}, extra...), "."), &out, &bytes.Buffer{})
	return out.String(), err
}

func TestNewFromPatchKeepsOnlyFindingsOnAddedLines(t *testing.T) {
	out, err := lintWithPatch(t, "--- a/m.go\n+++ b/m.go\n@@ -6,0 +7,1 @@\n+func Missing() {}\n")
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out, "m.go:7:6") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

func TestNewFromPatchDropsFindingsOutsideTheChange(t *testing.T) {
	out, err := lintWithPatch(t, "--- a/m.go\n+++ b/m.go\n@@ -1,0 +2,1 @@\n+package m\n")
	if err != nil || out != "" {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

func TestWholeFilesKeepsEveryFindingOfAChangedFile(t *testing.T) {
	out, err := lintWithPatch(t, "--- a/m.go\n+++ b/m.go\n@@ -1,0 +2,1 @@\n+package m\n", "-whole-files")
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out, "m.go:7:6") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

func TestNewFromPatchOutsideEveryLintedDirectoryReportsNothing(t *testing.T) {
	out, err := lintWithPatch(t, "--- a/other/x.go\n+++ b/other/x.go\n@@ -0,0 +1,1 @@\n+package x\n", "-format", "json")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

func TestNewCodeFlagsAreExclusive(t *testing.T) {
	err := app.Lint([]string{"-new", "-new-from-rev", "HEAD", module(t)}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("err = %v, want a usage error", err)
	}
}
