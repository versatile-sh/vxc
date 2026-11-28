package app_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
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

func golangciModule(t *testing.T) string {
	t.Helper()
	dir := module(t)
	if err := os.Remove(filepath.Join(dir, ".vxlint.yml")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func lintWithGolangciIssues(t *testing.T, issues string) (string, error) {
	t.Helper()
	dir := golangciModule(t)
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n" + issues
	for name, body := range map[string]string{
		"m.go":          "package m\n\nfunc init() {}\n\nfunc init() {}\n",
		".golangci.yml": cfg,
		"change.patch":  "--- a/m.go\n+++ b/m.go\n@@ -1,0 +2,1 @@\n+package m\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	var out bytes.Buffer
	err := app.Lint([]string{"-delegate=false", "."}, &out, &bytes.Buffer{})
	return out.String(), err
}

func TestGolangciIssuesNewFromPatchLimitsTheRunLikeTheFlag(t *testing.T) {
	out, err := lintWithGolangciIssues(t, "")
	if !errors.Is(err, app.ErrFindings) || out == "" {
		t.Fatalf("without the option: err=%v out=%q", err, out)
	}
	out, err = lintWithGolangciIssues(t, "issues:\n  new-from-patch: change.patch\n")
	if err != nil || strings.TrimSpace(out) != "0 issues." {
		t.Fatalf("with issues.new-from-patch: err=%v out=%q", err, out)
	}
}

func TestGolangciIssuesNewReportsNothingWhenOnlyANonGoFileChanged(t *testing.T) {
	dir := golangciModule(t)
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nissues:\n  new: true\n"
	for name, body := range map[string]string{".golangci.yml": cfg, "m.go": "package m\n\nfunc init() {}\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "x"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var out bytes.Buffer
	err := app.Lint([]string{"-delegate=false", "."}, &out, &bytes.Buffer{})
	if err != nil || strings.TrimSpace(out.String()) != "0 issues." {
		t.Fatalf("err=%v out=%q", err, out.String())
	}
}

func TestGolangciIssuesNewWithoutAParentCommitReportsEveryFinding(t *testing.T) {
	dir := golangciModule(t)
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nissues:\n  new: true\n"
	for name, body := range map[string]string{".golangci.yml": cfg, "m.go": "package m\n\nfunc init() {}\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "x"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-delegate=false", "."}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "m.go:3") || !strings.Contains(errOut.String(), "diff processor") {
		t.Fatalf("err=%v out=%q errOut=%q", err, out.String(), errOut.String())
	}
}
