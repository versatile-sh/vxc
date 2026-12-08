package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var typecheckDivergences = map[string]string{
	"import-whitespace": "#334: an unresolved import fails the typed load (exit 2), so a hosted syntax-mode analyzer does not lint the package",
}

func TestTypecheckRunWideMatchesGolangci(t *testing.T) {
	cases, err := filepath.Glob(filepath.Join("testdata", "typecheck", "*.txtar"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no cases: %v", err)
	}
	for _, path := range cases {
		name := strings.TrimSuffix(filepath.Base(path), ".txtar")
		t.Run(name, func(t *testing.T) {
			ar, err := txtar.ParseFile(path)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			var want string
			for _, f := range ar.Files {
				if f.Name == "want" {
					want = string(f.Data)
					continue
				}
				target := filepath.Join(dir, filepath.FromSlash(f.Name))
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				data := f.Data
				if f.Name == ".golangci.yml" {
					data = append(slices.Clip(data), "output:\n  formats:\n    json:\n      path: "+filepath.Join(dir, "report.json")+"\n"...)
				}
				if err := os.WriteFile(target, data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, exitLine, _ := strings.Cut(string(ar.Comment), "exit: ")
			exitLine, cwd, _ := strings.Cut(exitLine, "cwd: ")
			wantExit, _ := strconv.Atoi(strings.TrimSpace(exitLine))
			got, exit, stderr := typecheckRun(t, filepath.Join(dir, strings.TrimSpace(cwd)), filepath.Join(dir, "report.json"))
			same := got == want && exit == wantExit
			why, divergent := typecheckDivergences[name]
			switch {
			case same && divergent:
				t.Fatalf("listed as a divergence (%s) but now matches: drop it from the list", why)
			case divergent:
				t.Logf("divergence: %s", why)
			case !same:
				t.Fatalf("exit %d, want %d\n--- got\n%s--- want\n%s--- stderr\n%s", exit, wantExit, got, want, stderr)
			}
		})
	}
}

func typecheckRun(t *testing.T, dir, report string) (string, int, string) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	type issue struct {
		FromLinter, Text string
		Pos              struct {
			Filename     string
			Line, Column int
		}
	}
	var doc struct{ Issues []issue }
	if data, err := os.ReadFile(report); err == nil {
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("golangci-lint json report: %v\n%s", err, data)
		}
	}
	slices.SortStableFunc(doc.Issues, func(a, b issue) int {
		return cmp.Or(strings.Compare(a.Pos.Filename, b.Pos.Filename), cmp.Compare(a.Pos.Line, b.Pos.Line), cmp.Compare(a.Pos.Column, b.Pos.Column))
	})
	lines := make([]string, 0, len(doc.Issues))
	for _, f := range doc.Issues {
		at := fmt.Sprintf("%s:%d:%d", filepath.ToSlash(f.Pos.Filename), f.Pos.Line, f.Pos.Column)
		if f.Pos.Column == 0 {
			at = fmt.Sprintf("%s:%d", filepath.ToSlash(f.Pos.Filename), f.Pos.Line)
		}
		lines = append(lines, at+": "+f.Text+" ("+f.FromLinter+")\n")
	}
	return strings.Join(lines, ""), code, errOut.String()
}
