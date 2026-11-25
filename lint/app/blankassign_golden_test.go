package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

var dogsledDivergences = map[string]string{
	"syntax-error": "#498: a file that does not parse is a vxlint load error (stderr, exit 2) for that file only; golangci-lint prints it as a typecheck issue (exit 1) and runs no linter anywhere",
}

var dogsledFailures = map[string]string{
	"settings-max-text": "as int",
	"settings-max-list": "got unconvertible type",
	"settings-max-map":  "got unconvertible type",
}

type dogsledFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func dogsledMaterialise(t *testing.T, caseDir string) string {
	t.Helper()
	out := t.TempDir()
	skip := map[string]bool{"stdout.golden": true, "stderr.golden": true, "exit.golden": true}
	err := filepath.WalkDir(caseDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(caseDir, p)
		rel = filepath.ToSlash(rel)
		if skip[rel] {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		target := filepath.Join(out, filepath.FromSlash(strings.TrimSuffix(rel, ".txt")))
		if !strings.HasSuffix(rel, ".go.txt") {
			target = filepath.Join(out, filepath.FromSlash(rel))
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func dogsledRender(tree string, found []dogsledFinding) string {
	if len(found) == 0 {
		return "0 issues.\n"
	}
	var b strings.Builder
	for _, f := range found {
		name := filepath.ToSlash(f.File)
		fmt.Fprintf(&b, "%s:%d:%d: %s (dogsled)\n", name, f.Line, f.Col, f.Message)
		src, _ := os.ReadFile(filepath.Join(tree, filepath.FromSlash(name)))
		lines := strings.Split(string(src), "\n")
		line := ""
		if f.Line >= 1 && f.Line <= len(lines) {
			line = lines[f.Line-1]
		}
		tabs := len(line) - len(strings.TrimLeft(line, "\t"))
		b.WriteString(line + "\n")
		b.WriteString(strings.Repeat("\t", tabs) + strings.Repeat(" ", max(f.Col-1-tabs, 0)) + "^\n")
	}
	fmt.Fprintf(&b, "%d issues:\n* dogsled: %d\n", len(found), len(found))
	return b.String()
}

func dogsledRun(t *testing.T, tree string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(tree)
	var out, errOut bytes.Buffer
	code := app.Tool{}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []dogsledFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	switch code {
	case 0, 1:
		for _, f := range found {
			if f.Rule != "blank-assign" {
				t.Fatalf("finding rule %q, want blank-assign", f.Rule)
			}
		}
		if len(found) > 0 {
			code = 1
		}
		return dogsledRender(tree, found), code, errOut.String()
	}
	return "", code, errOut.String()
}

func TestDogsledGoldens(t *testing.T) {
	cases := dogsledCases(t)
	abs, err := filepath.Abs(dogsledSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	passed := 0
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			want := dogsledRead(t, abs, name, "stdout.golden")
			wantExit, _ := strconv.Atoi(strings.TrimSpace(dogsledRead(t, abs, name, "exit.golden")))
			got, exit, stderr := dogsledRun(t, dogsledMaterialise(t, filepath.Join(abs, name)))
			same := got == want && exit == wantExit
			if cause, ok := dogsledFailures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := dogsledDivergences[name]
			switch {
			case same && divergent:
				t.Fatalf("listed as a divergence (%s) but now matches: drop it from the list", why)
			case same:
				passed++
			case divergent:
				t.Logf("divergence: %s", why)
			default:
				t.Fatalf("exit %d, want %d\n--- got\n%s--- want\n%s--- stderr\n%s", exit, wantExit, got, want, stderr)
			}
		})
	}
	t.Logf("%d of %d cases match byte for byte, %d documented dogsledDivergences", passed, len(cases), len(dogsledDivergences))
}

const dogsledSpecRoot = "../rules/blankassign/testdata/spec"

func dogsledCases(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(dogsledSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) == 0 {
		t.Fatal("no spec cases")
	}
	return dirs
}

func dogsledRead(t *testing.T, parts ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
