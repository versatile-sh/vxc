package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var typecheckDivergences = map[string]string{
	"import-nonamed":        "#528: nonamedreturns is typed in golangci-lint but a syntax rule here, so nothing type-checks the run",
	"import-and-type-govet": "#334: an unresolved import fails the typed load, so the type error of the same package is not reported",
	"import-whitespace":     "#334: an unresolved import fails the typed load (exit 2), so a hosted syntax-mode analyzer does not lint the package",
}

var golangciLinter = map[string]string{"blank-assign": "dogsled", "no-init": "gochecknoinits", "max-line-length": "lll", "named-result": "nonamedreturns"}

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
				if err := os.WriteFile(target, f.Data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, exitLine, _ := strings.Cut(string(ar.Comment), "exit: ")
			exitLine, cwd, _ := strings.Cut(exitLine, "cwd: ")
			wantExit, _ := strconv.Atoi(strings.TrimSpace(exitLine))
			got, exit, stderr := typecheckRun(t, filepath.Join(dir, strings.TrimSpace(cwd)))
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

func typecheckRun(t *testing.T, dir string) (string, int, string) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []vxFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	lines := make([]string, 0, len(found))
	for _, f := range found {
		at := fmt.Sprintf("%s:%d:%d", filepath.ToSlash(f.File), f.Line, f.Col)
		if f.Col == 0 {
			at = fmt.Sprintf("%s:%d", filepath.ToSlash(f.File), f.Line)
		}
		linter := f.Rule
		if l, ok := golangciLinter[f.Rule]; ok {
			linter = l
		}
		lines = append(lines, at+": "+f.Message+" ("+linter+")\n")
	}
	return strings.Join(lines, ""), code, errOut.String()
}
