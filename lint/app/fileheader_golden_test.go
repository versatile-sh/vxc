package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/rules/fileheader"
)

const fileheaderSpecRoot = "../rules/fileheader/testdata/spec"

var fileheaderDivergences = map[string]string{
	"22-value-cycle": "#531, #489: two values that refer to each other are a configuration error naming the cycle (exit 3); golangci-lint 2.15.0 overflows the stack and the Go runtime exits 2",
	"33-not-enabled": "#517: settings without the linter enabled run nothing and exit 0; golangci-lint 2.15.0 exits 3 with no linters enabled",
}

var fileheaderFailures = map[string]string{
	"20-regexp-invalid":        "error parsing regexp",
	"22-value-cycle":           "values refer to themselves",
	"23-values-bad-type":       "expected a map",
	"24-values-unknown-kind":   "unknown value type vars",
	"26-template-path-missing": "no such file or directory",
	"30-template-list":         "expected type 'string'",
}

var fileheaderPinned = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

type fileheaderFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func fileheaderMaterialise(t *testing.T, caseDir string) string {
	t.Helper()
	out := t.TempDir()
	skip := map[string]bool{"NOTE": true, "exit": true, "expected.txt": true, "expected.json": true, "expected.stderr": true, "year": true, "mtime": true}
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
		if strings.HasSuffix(rel, ".go.txt") || strings.HasSuffix(rel, "go.mod.txt") {
			rel = strings.TrimSuffix(rel, ".txt")
		}
		target := filepath.Join(out, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			return os.Chtimes(p, fileheaderPinned, fileheaderPinned)
		}
		return err
	})
	if b, err := os.ReadFile(filepath.Join(caseDir, "mtime")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var file, day string
			if _, err := fmt.Sscan(line, &file, &day); err != nil {
				t.Fatal(err)
			}
			when, err := time.Parse("2006-01-02", day)
			if err != nil {
				t.Fatal(err)
			}
			when = when.Add(12 * time.Hour)
			if err := os.Chtimes(filepath.Join(out, file), when, when); err != nil {
				t.Fatal(err)
			}
		}
	}
	return out
}

func fileheaderRun(t *testing.T, tree string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(tree)
	var out, errOut bytes.Buffer
	code := app.Tool{Clock: func() time.Time { return fileheaderPinned }}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []fileheaderFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	switch code {
	case 0, 1:
		var b strings.Builder
		for _, f := range found {
			if f.Rule != fileheader.Name {
				t.Fatalf("finding rule %q, want %s", f.Rule, fileheader.Name)
			}
			fmt.Fprintf(&b, "%s:%d:%d: %s (goheader)\n", filepath.ToSlash(f.File), f.Line, f.Col, f.Message)
		}
		if len(found) > 0 {
			code = 1
		}
		return b.String(), code, errOut.String()
	}
	return "", code, errOut.String()
}

func TestFileHeaderGoldens(t *testing.T) {
	entries, err := os.ReadDir(fileheaderSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(fileheaderSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	cases, passed := 0, 0
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		cases++
		t.Run(name, func(t *testing.T) {
			read := func(file string) string {
				b, err := os.ReadFile(filepath.Join(abs, name, file))
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			want := read("expected.txt")
			wantExit, _ := strconv.Atoi(strings.TrimSpace(read("exit")))
			got, exit, stderr := fileheaderRun(t, fileheaderMaterialise(t, filepath.Join(abs, name)))
			same := got == want && exit == wantExit
			if cause, ok := fileheaderFailures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := fileheaderDivergences[name]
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
	if cases != 33 {
		t.Fatalf("%d spec cases, want 33", cases)
	}
	t.Logf("%d of %d cases match byte for byte, %d documented divergences pinned to 2026", passed, cases, len(fileheaderDivergences))
}
