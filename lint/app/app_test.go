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

func module(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.22\n",
		"m.go":        "// Package m is a fixture.\npackage m\n\n// Documented is fine.\nfunc Documented() error { return nil }\n\nfunc Missing() {}\n",
		"use.go":      "package m\n\n// Use drops an error.\nfunc Use() { Documented() }\n",
		"clean.go":    "package m\n",
		".vxlint.yml": "rules: {}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLintPrintsFindingsAndReturnsErrFindings(t *testing.T) {
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-workers", "2", module(t)}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("err = %v, want ErrFindings", err)
	}
	if !strings.Contains(out.String(), "m.go:7:6: exported Missing has no doc comment") {
		t.Fatalf("out = %q", out.String())
	}
	if !strings.Contains(errOut.String(), "files=3 excluded=0") || !strings.Contains(errOut.String(), "findings=1") {
		t.Fatalf("errOut = %q", errOut.String())
	}
}

func TestLintCountPrintsOnlyTheTotals(t *testing.T) {
	var out, errOut bytes.Buffer
	_ = app.Lint([]string{"-count", module(t)}, &out, &errOut)
	if out.Len() != 0 || !strings.Contains(errOut.String(), "findings=1") {
		t.Fatalf("out=%q errOut=%q", out.String(), errOut.String())
	}
}

func TestBadInvocationsAreErrors(t *testing.T) {
	check := func(err error, args []string) {
		if err == nil || errors.Is(err, app.ErrFindings) {
			t.Errorf("%q = %v, want a usage error", args, err)
		}
	}
	for _, args := range [][]string{{"-schedule", "pool"}, {"-nope"}} {
		check(app.Lint(args, &bytes.Buffer{}, &bytes.Buffer{}), args)
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(filepath.Base(name), ".golangci.") {
			_ = os.Remove(filepath.Join(dir, ".vxlint.yml"))
		}
	}
}

func TestLintOfASubtreeUsesTheRealModuleRoot(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n", "utils/u.go": "package utils\n"})
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-rules", "layout", filepath.Join(dir, "utils")}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "utils") {
		t.Fatalf("err=%v out=%q errOut=%q", err, out.String(), errOut.String())
	}
}

func TestLintRefusesAWorkspaceRoot(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.work": "go 1.22\n\nuse ./a\n", "a/go.mod": "module a\n", "a/a.go": "package a\n"})
	if err := app.Lint([]string{dir}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "workspace") {
		t.Fatalf("err = %v, want a workspace error", err)
	}
}

func TestLintFailsWhenNoGoFileIsFound(t *testing.T) {
	err := app.Lint([]string{t.TempDir()}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || errors.Is(err, app.ErrFindings) || !strings.Contains(err.Error(), "no go files to analyze") {
		t.Fatalf("err = %v", err)
	}
}

func TestLintFollowsASymlinkedRoot(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n", "utils/u.go": "package utils\n"})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := app.Lint([]string{"-rules", "layout", link}, &out, &bytes.Buffer{}); !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "utils") {
		t.Fatalf("err = %v, out = %q", err, out.String())
	}
}

func TestLintHonoursTheTagsFlagAndGOFLAGS(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n", ".vxlint.yml": "rules: {}\n", "a.go": "package m\n", "t.go": "//go:build integration\n\npackage m\n\nfunc Tagged() {}\n"})
	t.Setenv("GOFLAGS", "")
	if err := app.Lint([]string{dir}, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatalf("without the tag: %v", err)
	}
	if err := app.Lint([]string{"-tags", "integration", dir}, &bytes.Buffer{}, &bytes.Buffer{}); !errors.Is(err, app.ErrFindings) {
		t.Fatalf("-tags: %v", err)
	}
	t.Setenv("GOFLAGS", "-tags=integration")
	if err := app.Lint([]string{dir}, &bytes.Buffer{}, &bytes.Buffer{}); !errors.Is(err, app.ErrFindings) {
		t.Fatalf("GOFLAGS: %v", err)
	}
}

func TestLintRulesSelectsAndValidates(t *testing.T) {
	var out bytes.Buffer
	if err := app.Lint([]string{"-rules", "adr-ref", module(t)}, &out, &bytes.Buffer{}); err != nil || out.Len() != 0 {
		t.Fatalf("adr-ref only: err=%v out=%q", err, out.String())
	}
	if err := app.Lint([]string{"-rules", "doc-comment,adr-ref", module(t)}, &bytes.Buffer{}, &bytes.Buffer{}); !errors.Is(err, app.ErrFindings) {
		t.Fatalf("doc-comment: %v", err)
	}
	err := app.Lint([]string{"-rules", "doc-comment,nope", module(t)}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || errors.Is(err, app.ErrFindings) || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("unknown rule: %v", err)
	}
}

func TestLintHelpSucceedsAndExtraArgumentsFail(t *testing.T) {
	var errOut bytes.Buffer
	if err := app.Lint([]string{"-h"}, &bytes.Buffer{}, &errOut); err != nil || !strings.Contains(errOut.String(), "usage: vxlint") {
		t.Fatalf("-h: err=%v usage=%q", err, errOut.String())
	}
	if err := app.Lint([]string{module(t), module(t)}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("two directories: %v", err)
	}
}

func TestNolintOverAMultiLineStatementInABodyStillSuppresses(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a.go":   "// Package m is a fixture.\npackage m\n\n// F spans lines.\nfunc F(a, b int) int {\n\t//nolint:doc-comment\n\tx := g(a, // inline\n\t\tb)\n\treturn x\n}\n\nfunc g(a, b int) int { return a + b }\n",
		"b.go":   "package m\n\n// H has an inline comment.\nfunc H() {\n\t_ = 1 // inline\n}\n",
	})
	var out, errOut bytes.Buffer
	_ = app.Lint([]string{"-rules", "doc-comment", dir}, &out, &errOut)
	if strings.Contains(out.String(), "a.go") || !strings.Contains(out.String(), "b.go:5:8: inline comment") {
		t.Fatalf("out = %q", out.String())
	}
}

func TestASyntaxErrorInABodyIsReportedByDefaultAndWithFullParse(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a.go":   "// Package m is a fixture.\npackage m\n\n// F is broken inside.\nfunc F() {\n\tx := := 1\n}\n",
	})
	var out, errOut bytes.Buffer
	if err := app.Lint([]string{"-rules", "no-init", dir}, &out, &errOut); !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "a.go:6") {
		t.Fatalf("err = %v, errOut = %q, want a typecheck finding at a.go:6 by default", err, out.String())
	}
	errOut.Reset()
	if err := app.Lint([]string{"-full-parse", "-rules", "no-init", dir}, &out, &errOut); !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "a.go:6") {
		t.Fatalf("err = %v, errOut = %q, want a typecheck finding at a.go:6", err, out.String())
	}
	write(t, dir, map[string]string{".vxlint.yml": "full-parse: true\n"})
	errOut.Reset()
	if err := app.Lint([]string{"-rules", "no-init", dir}, &out, &errOut); !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "a.go:6") {
		t.Fatalf("config full-parse: err = %v, out = %q", err, out.String())
	}
}

func TestUniqByLineKeepsOneFindingPerLineUnlessTurnedOff(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": "package m\n\nimport \"fmt\"\n\nfunc init() { fmt.Println() }\n"})
	var out bytes.Buffer
	_ = app.Lint([]string{"-rules", "no-init,forbid-call", dir}, &out, &bytes.Buffer{})
	if n := strings.Count(out.String(), "a.go:5"); n != 1 || !strings.Contains(out.String(), "forbidden") {
		t.Fatalf("default out = %q", out.String())
	}
	write(t, dir, map[string]string{".vxlint.yml": "uniq-by-line: false\n"})
	out.Reset()
	_ = app.Lint([]string{"-rules", "no-init,forbid-call", dir}, &out, &bytes.Buffer{})
	if n := strings.Count(out.String(), "a.go:5"); n != 2 {
		t.Fatalf("uniq-by-line: false out = %q", out.String())
	}
}

func TestRulesFlagSelectsNolintUnused(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": "package m\n\nvar x = 1 //nolint:gochecknoinits\n"})
	var out bytes.Buffer
	err := app.Lint([]string{"-no-config", "-rules", "no-init,nolint-unused", dir}, &out, &bytes.Buffer{})
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "directive `//nolint:gochecknoinits` is unused for linter \"gochecknoinits\"") {
		t.Errorf("err = %v, out = %q, want the unused directive reported", err, out.String())
	}
}

func TestAGeneratedFileThatDoesNotParseFailsLikeAHandWrittenOne(t *testing.T) {
	run := func(header string) (string, string, error) {
		dir := t.TempDir()
		write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", ".vxlint.yml": "rules: {}\n", "g.go": header + "\npackage m\n\nfunc F() {\n\tx := \n}\n\nvar y = 'ab'\n"})
		var out, errOut bytes.Buffer
		err := app.Lint([]string{dir}, &out, &errOut)
		return strings.ReplaceAll(out.String(), dir, "."), strings.ReplaceAll(errOut.String(), dir, "."), err
	}
	genOut, genErr, genRC := run("// Code generated by tool. DO NOT EDIT.")
	plainOut, plainErr, plainRC := run("// Code generated by tool. DO NOT EDIT?")
	if genOut != plainOut || genErr != plainErr || !errors.Is(genRC, app.ErrFindings) || !errors.Is(plainRC, app.ErrFindings) || !strings.Contains(genOut, "g.go:6:1") {
		t.Fatalf("generated: %q %q %v\nplain: %q %q %v", genOut, genErr, genRC, plainOut, plainErr, plainRC)
	}
}

func TestAMarkedGeneratedFileFollowsTheGeneratedMode(t *testing.T) {
	for _, mode := range []string{"lax", "strict", "disable"} {
		dir := t.TempDir()
		write(t, dir, map[string]string{
			"go.mod":        "module example.com/m\n\ngo 1.22\n",
			".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n  exclusions:\n    generated: " + mode + "\nissues:\n  uniq-by-line: false\n",
			"marked.go":     "// Code generated by tool. DO NOT EDIT.\n\npackage m\n\nfunc init() {}\n",
			"comment.go":    "// This is an autogenerated file by a tool.\n\npackage m\n\nfunc init() {}\n",
			"plain.go":      "package m\n\nfunc init() {}\n",
		})
		var out, errOut bytes.Buffer
		_ = app.Lint([]string{"-no-cache", "-timings", "-delegate=false", dir}, &out, &errOut)
		skipped := "generated: skipped=1 bytes="
		if mode == "disable" {
			skipped = "generated: skipped=0 bytes="
		}
		if !strings.Contains(errOut.String(), skipped) {
			t.Errorf("%s: want %q in %q", mode, skipped, errOut.String())
		}
		got := out.String()
		if strings.Contains(got, "marked.go:5:1") != (mode == "disable") || strings.Contains(got, "comment.go:5:1") != (mode != "lax") || !strings.Contains(got, "plain.go:3:1") {
			t.Errorf("%s: findings %q, want plain.go, comment.go unless lax and marked.go under disable", mode, got)
		}
	}
}

func TestAdrRefReadsProtoCommentsOfTheModule(t *testing.T) {
	dir := t.TempDir()
	fill := strings.NewReplacer("{REF}", "AD"+"R", "{DIR}", "ad"+"r").Replace
	write(t, dir, map[string]string{
		"go.mod":                "module example.com/m\n\ngo 1.22\n",
		"a.go":                  "// Package m is a fixture.\npackage m\n",
		"api/order.proto":       fill("syntax = \"proto3\";\n\n// Order is placed per {REF}-0007.\nmessage Order {\n  string note = 1 [json_name = \"see_{DIR}_12\"];\n}\n"),
		"legacy/old.proto":      fill("// {REF}-1\n"),
		"nested/go.mod":         "module example.com/n\n\ngo 1.22\n",
		"nested/n.proto":        fill("// {REF}-2\n"),
		"testdata/t.proto":      fill("// {REF}-3\n"),
		".vxlint.yml":           "overrides:\n  - files: ['legacy/**']\n    rules: {adr-ref: off}\n",
		"api/clean.proto":       fill("// nothing here\n"),
		"api/quoted.proto":      fill("message M { string s = 1 [default = \"{REF}-9\"]; }\n"),
		"api/block.proto":       fill("/* docs/{DIR}/0003-money.md */\n"),
		"api/_ignored/ig.proto": fill("// {REF}-4\n"),
	})
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-no-cache", "-rules", "adr-ref", dir}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("err = %v, errOut = %q", err, errOut.String())
	}
	got := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []string{filepath.Join(dir, "api", "block.proto") + ":1:1: ", filepath.Join(dir, "api", "order.proto") + ":3:1: "}
	if len(got) != len(want) {
		t.Fatalf("out = %q, want findings at %q", out.String(), want)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) || !strings.Contains(got[i], "design-record reference") {
			t.Errorf("finding %d = %q, want prefix %q", i, got[i], want[i])
		}
	}
}
