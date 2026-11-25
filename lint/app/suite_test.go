package app_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

func TestVxcYmlLintSectionWinsOverThePerToolFile(t *testing.T) {
	dir := fixture(t, map[string]string{".git/HEAD": "", "m.go": missing, "vxc.yml": "lint:\n  rules: {doc-comment: off}\n", ".vxlint.yml": "rules: {doc-comment: warn}\n"})
	out, errOut, err := lint("-explain-config", dir)
	if err != nil || out != "" {
		t.Fatalf("the lint: section must win: out=%q err=%v", out, err)
	}
	if !strings.Contains(errOut, ".vxlint.yml is ignored") || !strings.Contains(errOut, "vxlint: config "+filepath.Join(dir, "vxc.yml")+" (lint: section)") {
		t.Fatalf("errOut=%q", errOut)
	}
	if out, _, _ := lint("-config", filepath.Join(dir, ".vxlint.yml"), dir); !strings.Contains(out, "warning:") {
		t.Fatalf("-config beats vxc.yml: out=%q", out)
	}
}

func TestVxcYmlWithoutALintSectionKeepsThePerToolFile(t *testing.T) {
	dir := fixture(t, map[string]string{".git/HEAD": "", "m.go": missing, "vxc.yml": "fmt:\n  enable: [gofmt]\n", ".vxlint.yaml": "rules: {doc-comment: warn}\n"})
	out, errOut, err := lint("-explain-config", dir)
	if err != nil || !strings.Contains(out, "warning:") || !strings.Contains(errOut, "vxlint: config "+filepath.Join(dir, ".vxlint.yaml")) {
		t.Fatalf("out=%q errOut=%q err=%v", out, errOut, err)
	}
}

func TestBothSpellingsOfThePerToolFileAreAnError(t *testing.T) {
	dir := fixture(t, map[string]string{".git/HEAD": "", "m.go": missing, ".vxlint.yml": "", ".vxlint.yaml": ""})
	if _, _, err := lint(dir); err == nil || errors.Is(err, app.ErrFindings) || !strings.Contains(err.Error(), "keep one") {
		t.Fatalf("err=%v", err)
	}
}

func TestAMisspelledLintKeyNamesTheClosestOne(t *testing.T) {
	dir := fixture(t, map[string]string{".git/HEAD": "", "m.go": missing, "vxc.yml": "lint:\n  rulse: {doc-comment: off}\n"})
	if _, _, err := lint(dir); err == nil || !strings.Contains(err.Error(), `vxc.yml:2: lint: unknown key "rulse"; did you mean "rules"?`) {
		t.Fatalf("err=%v", err)
	}
	dir = fixture(t, map[string]string{".git/HEAD": "", "m.go": missing, "vxc.yml": "lnt:\n  rules: {doc-comment: off}\n"})
	if _, _, err := lint(dir); err == nil || !strings.Contains(err.Error(), `did you mean "lint"?`) {
		t.Fatalf("err=%v", err)
	}
}

func TestGolangciFallbackIsUnchangedWithoutVxcYml(t *testing.T) {
	dir := fixture(t, map[string]string{".git/HEAD": "", "m.go": missing, ".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n"})
	out, errOut, err := lint("-explain-config", dir)
	if err != nil || out != "" || !strings.Contains(errOut, ".golangci.yml (golangci-lint config, read through)") {
		t.Fatalf("out=%q errOut=%q err=%v", out, errOut, err)
	}
}
