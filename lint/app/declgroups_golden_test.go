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

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/rules/declgroups"
)

const declgroupsSpecRoot = "../rules/declgroups/testdata/spec"

var declgroupsDivergences = map[string]string{
	"12-all-on":         "golangci-lint 2.15.0 sorts issues unstably from 13 in a run, so 4 ties between a main issue and a related line come out related first; vxlint keeps the main issue first (#479 orders related lines after their main). Same issues, same positions",
	"14-tie-large":      "the same unstable tie order from 13 issues on; the case exists to record it, and vxlint keeps the main issue first (#479 orders related lines after their main). Same issues, same positions",
	"22-line-directive": "the same unstable tie order (20 issues in the run); every position, including the related lines moved onto their main issue by //line, is identical",
	"27-syntax-error":   "#498, #504: a file that does not parse is a vxlint load error (stderr, exit 2); golangci-lint prints typecheck issues (exit 1) and runs no linter anywhere",
}

var declgroupsRenderLimit = "the golden compares findings (file, line, column, message, order) and the exit code, rendered from vxlint's JSON output by declgroupsRender into the peer's text shape (no column when it is 0, a ' (grouper)' suffix); vxlint's own text format differs from the peer's there (a ':0' column and no linter suffix), tracked by #534 and #533, so no case here compares the real text bytes; a //line directive that names no column shows it"

var declgroupsFailures = map[string]string{
	"32-config-yes":            "as bool",
	"33-config-list":           "as bool",
	"34-config-scalar-section": "must be a mapping",
}

var declgroupsSameIssues = map[string]bool{"12-all-on": true, "14-tie-large": true, "22-line-directive": true}

func sortedLines(s string) string {
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

type declgroupsFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func declgroupsMaterialise(t *testing.T, caseDir string) string {
	t.Helper()
	out := t.TempDir()
	skip := map[string]bool{"NOTE": true, "exit": true, "expected.txt": true, "expected.json": true, "expected.stderr": true}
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

func declgroupsRender(found []declgroupsFinding) string {
	var b strings.Builder
	for _, f := range found {
		msg := f.Message
		pos := fmt.Sprintf("%s:%d:%d", filepath.ToSlash(f.File), f.Line, f.Col)
		if f.Col == 0 {
			pos = fmt.Sprintf("%s:%d", filepath.ToSlash(f.File), f.Line)
		}
		fmt.Fprintf(&b, "%s: %s (grouper)\n", pos, msg)
	}
	return b.String()
}

func declgroupsRun(t *testing.T, tree string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(tree)
	var out, errOut bytes.Buffer
	code := app.Tool{}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []declgroupsFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	switch code {
	case 0, 1:
		for _, f := range found {
			if f.Rule != declgroups.Name {
				t.Fatalf("finding rule %q, want %s", f.Rule, declgroups.Name)
			}
		}
		if len(found) > 0 {
			code = 1
		}
		return declgroupsRender(found), code, errOut.String()
	}
	return "", code, errOut.String()
}

func TestDeclGroupsGoldens(t *testing.T) {
	entries, err := os.ReadDir(declgroupsSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(declgroupsSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	cases, passed := 0, 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		cases++
		name := e.Name()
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
			got, exit, stderr := declgroupsRun(t, declgroupsMaterialise(t, filepath.Join(abs, name)))
			same := got == want && exit == wantExit
			if cause, ok := declgroupsFailures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := declgroupsDivergences[name]
			switch {
			case same && divergent:
				t.Fatalf("listed as a divergence (%s) but now matches: drop it from the list", why)
			case same:
				passed++
			case divergent:
				if declgroupsSameIssues[name] && (exit != wantExit || sortedLines(got) != sortedLines(want)) {
					t.Fatalf("tie-order divergence, but the issues differ\n--- got\n%s--- want\n%s", got, want)
				}
				t.Logf("divergence: %s", why)
			default:
				t.Fatalf("exit %d, want %d\n--- got\n%s--- want\n%s--- stderr\n%s", exit, wantExit, got, want, stderr)
			}
		})
	}
	if cases != 39 {
		t.Fatalf("%d spec cases, want 39", cases)
	}
	t.Logf("%d of %d cases give the same findings and exit code, %d documented divergences; %s", passed, cases, len(declgroupsDivergences), declgroupsRenderLimit)
}
