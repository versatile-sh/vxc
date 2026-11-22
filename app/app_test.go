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
