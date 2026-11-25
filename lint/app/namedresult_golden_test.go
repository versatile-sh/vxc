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
	"github.com/versatile-sh/vxc/lint/rules/namedresult"
)

const namedresultSpecRoot = "../rules/namedresult/testdata/spec"

var namedresultDivergences = map[string]string{
	"17-report-error-in-defer-quoted-hex-string": "#485: a string ParseBool rejects is a configuration error with exit 2 and vxlint's own message; golangci-lint 2.15.0 exits 3",
	"18-report-error-in-defer-yaml-word-yes":     "#485: a string ParseBool rejects is a configuration error with exit 2; golangci-lint 2.15.0 exits 3",
	"19-report-error-in-defer-a-list":            "#485: a list for a bool setting is a configuration error with exit 2; golangci-lint 2.15.0 exits 3",
	"22-allow-unused-yaml-word-yes":              "#485: a string ParseBool rejects is a configuration error with exit 2; golangci-lint 2.15.0 exits 3",
	"40-allow-unused-quoted-hex-string":          "#485: a string ParseBool rejects is a configuration error with exit 2; golangci-lint 2.15.0 exits 3",
	"41-allow-unused-a-list":                     "#485: a list for a bool setting is a configuration error with exit 2; golangci-lint 2.15.0 exits 3",
	"28-syntax-error":                            "#498, #504: a file that does not parse is a vxlint load error (stderr, exit 2); golangci-lint prints typecheck issues (exit 1) and runs no linter anywhere",
	"29-type-error":                              "#528: golangci-lint reports only the typecheck issues when a package does not type-check; vxlint reports the named results of the files it parses and prints no typecheck line",
	"44-type-error-only":                         "#528: the same silence on a type error; vxlint reports the named results and prints no typecheck line",
	"45-unresolved-import-only":                  "#528: the same silence on an unresolved import; vxlint reports the named results and prints no typecheck line",
	"30-not-enabled":                             "#517: settings without the linter enabled run nothing and exit 0; golangci-lint 2.15.0 exits 3 with no linters enabled",
}

var namedresultFailures = map[string]string{
	"17-report-error-in-defer-quoted-hex-string": "as bool",
	"18-report-error-in-defer-yaml-word-yes":     "as bool",
	"19-report-error-in-defer-a-list":            "as bool",
	"22-allow-unused-yaml-word-yes":              "as bool",
	"40-allow-unused-quoted-hex-string":          "as bool",
	"41-allow-unused-a-list":                     "as bool",
}

type namedresultFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func namedresultMaterialise(t *testing.T, caseDir string) string {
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

func namedresultRun(t *testing.T, tree string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(tree)
	var out, errOut bytes.Buffer
	code := app.Tool{}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []namedresultFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	switch code {
	case 0, 1:
		var b strings.Builder
		for _, f := range found {
			if f.Rule != namedresult.Name {
				t.Fatalf("finding rule %q, want %s", f.Rule, namedresult.Name)
			}
			fmt.Fprintf(&b, "%s:%d:%d: %s (nonamedreturns)\n", filepath.ToSlash(f.File), f.Line, f.Col, f.Message)
		}
		if len(found) > 0 {
			code = 1
		}
		return b.String(), code, errOut.String()
	}
	return "", code, errOut.String()
}

func TestNamedResultGoldens(t *testing.T) {
	entries, err := os.ReadDir(namedresultSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(namedresultSpecRoot)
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
			got, exit, stderr := namedresultRun(t, namedresultMaterialise(t, filepath.Join(abs, name)))
			same := got == want && exit == wantExit
			if cause, ok := namedresultFailures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := namedresultDivergences[name]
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
	if cases != 46 {
		t.Fatalf("%d spec cases, want 46", cases)
	}
	t.Logf("%d of %d cases match byte for byte, %d documented divergences", passed, cases, len(namedresultDivergences))
}
