package app_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/app"
)

func module(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":   "module example.com/m\n\ngo 1.22\n",
		"m.go":     "// Package m is a fixture.\npackage m\n\n// Documented is fine.\nfunc Documented() error { return nil }\n\nfunc Missing() {}\n",
		"use.go":   "package m\n\n// Use drops an error.\nfunc Use() { Documented() }\n",
		"clean.go": "package m\n",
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
	_ = app.Lint([]string{"-count", "-schedule", "shards", module(t)}, &out, &errOut)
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
	for _, args := range [][]string{{"-schedule", "nope"}, {"-nope"}} {
		check(app.Lint(args, &bytes.Buffer{}, &bytes.Buffer{}), args)
	}
	for _, args := range [][]string{nil, {"nope"}, {"probe"}, {"probe", "nope"}, {"run"}} {
		check(app.Bench(args, &bytes.Buffer{}, &bytes.Buffer{}), args)
	}
}

func TestProbesRunOnAModule(t *testing.T) {
	dir := module(t)
	for probe, want := range map[string]string{
		"phases":    "typesroot roots=1",
		"schedules": "perfile files=3 findings=1",
		"daemon":    "rechecked=1",
		"parse":     "goparser files=3 excluded=0",
	} {
		var out bytes.Buffer
		if err := app.Bench([]string{"probe", probe, dir}, &out, &bytes.Buffer{}); err != nil {
			t.Fatalf("probe %s: %v", probe, err)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("probe %s printed %q, want %q", probe, out.String(), want)
		}
	}
}

func TestDaemonProbeFindsTheDiscardedError(t *testing.T) {
	var out bytes.Buffer
	if err := app.Bench([]string{"probe", "daemon", module(t)}, &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "unchecked_error_calls=1") {
		t.Fatalf("out = %q", out.String())
	}
}

func TestBenchMeasuresEveryRunAndKeepsTheLastOutput(t *testing.T) {
	dir := t.TempDir()
	suite := filepath.Join(dir, "s.json")
	body := `{"name":"s","dir":".","warmup":1,"runs":2,"commands":[{"name":"echo","tier":"t","argv":["sh","-c","echo hi"],"reset":["cache","` + filepath.Join(dir, "abs") + `"]}]}`
	if err := os.WriteFile(suite, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"cache", "abs"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if err := app.Bench([]string{"run", "-out", dir, suite}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "\ns\techo\tt\t\t"); got != 3 {
		t.Fatalf("%d measured lines, want 3 (one warm-up, two runs):\n%s", got, out.String())
	}
	for _, d := range []string{"cache", "abs"} {
		if _, err := os.Stat(filepath.Join(dir, d)); !os.IsNotExist(err) {
			t.Fatalf("reset path %s survived", d)
		}
	}
	last, err := os.ReadFile(filepath.Join(dir, "echo-cpus.txt"))
	if err != nil || string(last) != "hi\n" {
		t.Fatalf("last output %q, %v", last, err)
	}
	if !strings.Contains(errOut.String(), "runs=2") {
		t.Fatalf("summary %q", errOut.String())
	}
}

func TestBenchStopsARunAtTheTimeoutAndMovesOn(t *testing.T) {
	dir := t.TempDir()
	suite := filepath.Join(dir, "s.json")
	body := `{"name":"s","dir":".","runs":3,"timeout_s":1,"cpu_sets":["0","0-1"],"commands":[{"name":"slow","argv":["sleep","5"]}]}`
	if err := os.WriteFile(suite, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	err := app.Bench([]string{"run", suite}, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "no valid sample") {
		t.Fatalf("err = %v, want a no-valid-sample failure", err)
	}
	if got := strings.Count(out.String(), "\t-9\n"); got != 2 {
		t.Fatalf("%d timed-out lines, want one per CPU set:\n%s", got, out.String())
	}
	if !strings.Contains(out.String(), "\tslow\t\t0-1\t0\t") {
		t.Fatalf("missing the 0-1 CPU set row:\n%s", out.String())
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
	if err == nil || errors.Is(err, app.ErrFindings) || !strings.Contains(err.Error(), "no Go files") {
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
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n", "a.go": "package m\n", "t.go": "//go:build integration\n\npackage m\n\nfunc Tagged() {}\n"})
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
	if err := app.Lint([]string{"-h"}, &bytes.Buffer{}, &errOut); err != nil || !strings.Contains(errOut.String(), "usage: gvlint") {
		t.Fatalf("-h: err=%v usage=%q", err, errOut.String())
	}
	dir := module(t)
	if err := app.Lint([]string{dir, dir}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || errors.Is(err, app.ErrFindings) {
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

func TestFullParseReportsASyntaxErrorInABody(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a.go":   "// Package m is a fixture.\npackage m\n\n// F is broken inside.\nfunc F() {\n\tx := := 1\n}\n",
	})
	var out, errOut bytes.Buffer
	if err := app.Lint([]string{"-rules", "no-init", dir}, &out, &errOut); err != nil {
		t.Fatalf("the shallow path should not parse the body, err = %v", err)
	}
	errOut.Reset()
	if err := app.Lint([]string{"-full-parse", "-rules", "no-init", dir}, &out, &errOut); err == nil || !strings.Contains(errOut.String(), "a.go:6") {
		t.Fatalf("err = %v, errOut = %q, want a syntax error at a.go:6", err, errOut.String())
	}
	write(t, dir, map[string]string{".gvlint.yml": "full-parse: true\n"})
	errOut.Reset()
	if err := app.Lint([]string{"-rules", "no-init", dir}, &out, &errOut); err == nil || !strings.Contains(errOut.String(), "a.go:6") {
		t.Fatalf("config full-parse: err = %v, errOut = %q", err, errOut.String())
	}
}
