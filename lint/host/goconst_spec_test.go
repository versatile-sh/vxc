package host_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host"
)

func runGoconstOnSource(t *testing.T, settings map[string]any, src string) ([]string, error) {
	t.Helper()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "goconst" })
	a, err := host.Linters[i].Configure(settings)
	if err != nil {
		return nil, err
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Importer: importer.Default()}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := conf.Check("p", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	var msgs []string
	pass := &analysis.Pass{
		Analyzer:  a,
		Fset:      fset,
		Files:     []*ast.File{f},
		Pkg:       pkg,
		TypesInfo: info,
		Report: func(d analysis.Diagnostic) {
			msgs = append(msgs, d.Message)
		},
	}
	if _, err := a.Run(pass); err != nil {
		t.Fatal(err)
	}
	return msgs, nil
}

func TestGoconstSpecExamples(t *testing.T) {
	cases := []struct {
		name         string
		settings     map[string]any
		src          string
		wantContains []string
		wantCount    int
		wantErr      string
	}{
		{
			name:     "default repeated literal",
			settings: map[string]any{},
			src: `package p
func f() {
	a := "hello"
	b := "hello"
	c := "hello"
	_, _, _ = a, b, c
}
`,
			wantContains: []string{"string `hello` has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "matching existing constant",
			settings: map[string]any{},
			src: `package p
const Existing = "already"
func f() {
	a := "already"
	b := "already"
	c := "already"
	_, _, _ = a, b, c
}
`,
			wantContains: []string{"string `already` has 3 occurrences, but such constant `Existing` already exists"},
			wantCount:    1,
		},
		{
			name:     "backtick string emitted unquoted",
			settings: map[string]any{},
			src: `package p
func f() {
	a := "has` + "`" + `tick"
	b := "has` + "`" + `tick"
	c := "has` + "`" + `tick"
	_, _, _ = a, b, c
}
`,
			wantContains: []string{"string has`tick has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "default excludes calls",
			settings: map[string]any{},
			src: `package p
func sink(string) {}
func f() {
	sink("callme")
	sink("callme")
	sink("callme")
}
`,
			wantCount: 0,
		},
		{
			name:     "ignore-calls false checks calls",
			settings: map[string]any{"ignore-calls": false},
			src: `package p
func sink(string) {}
func f() {
	sink("callme")
	sink("callme")
	sink("callme")
}
`,
			wantContains: []string{"string `callme` has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "ignore-calls false with single Call clears default",
			settings: map[string]any{"ignore-calls": false, "exclude-types": []any{"Call"}},
			src: `package p
func sink(string) {}
func f() {
	sink("callme")
	sink("callme")
	sink("callme")
}
`,
			wantContains: []string{"string `callme` has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "ignore-calls false with Call and Return keeps both excluded",
			settings: map[string]any{"ignore-calls": false, "exclude-types": []any{"Call", "Return"}},
			src: `package p
func sink(string) {}
func f(n int) string {
	sink("callme")
	sink("callme")
	sink("callme")
	if n == 1 { return "ret" }
	if n == 2 { return "ret" }
	return "ret"
}
`,
			wantCount: 0,
		},
		{
			name:     "exclude-types Return with omitted ignore-calls checks calls",
			settings: map[string]any{"exclude-types": []any{"Return"}},
			src: `package p
func sink(string) {}
func f(n int) string {
	sink("callme")
	sink("callme")
	sink("callme")
	if n == 1 { return "ret" }
	if n == 2 { return "ret" }
	return "ret"
}
`,
			wantContains: []string{"string `callme` has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "empty exclude-types with omitted ignore-calls still excludes calls",
			settings: map[string]any{"exclude-types": []any{}},
			src: `package p
func sink(string) {}
func f() {
	sink("callme")
	sink("callme")
	sink("callme")
}
`,
			wantCount: 0,
		},
		{
			name:     "unknown exclude-types rejected",
			settings: map[string]any{"exclude-types": []any{"Nope"}},
			wantErr:  "unknown type Nope",
		},
		{
			name:     "invalid ignore-string-values regex ignores nothing",
			settings: map[string]any{"ignore-string-values": []any{"("}},
			src: `package p
func f() {
	a := "hello"
	b := "hello"
	c := "hello"
	_, _, _ = a, b, c
}
`,
			wantCount: 1,
		},
		{
			name:     "numbers min max",
			settings: map[string]any{"numbers": true, "min": 10, "max": 100, "min-len": 2},
			src: `package p
func f() {
	a := 42
	b := 42
	c := 42
	_, _, _ = a, b, c
}
`,
			wantContains: []string{"string `42` has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "newline string uses double quotes",
			settings: map[string]any{},
			src: `package p
func f() {
	a := "a\nb"
	b := "a\nb"
	c := "a\nb"
	_, _, _ = a, b, c
}
`,
			wantContains: []string{`string "a\nb" has 3 occurrences, make it a constant`},
			wantCount:    1,
		},
		{
			name:     "double quote inside a string keeps raw quoting",
			settings: map[string]any{},
			src: `package p
func f() {
	a := "a\"b"
	b := "a\"b"
	c := "a\"b"
	_, _, _ = a, b, c
}
`,
			wantContains: []string{"string `a\"b` has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "backtick keeps newline verbatim",
			settings: map[string]any{},
			src: `package p
func f() {
	a := "a\x60\nb"
	b := "a\x60\nb"
	c := "a\x60\nb"
	_, _, _ = a, b, c
}
`,
			wantContains: []string{"string a`\nb has 3 occurrences, make it a constant"},
			wantCount:    1,
		},
		{
			name:     "find-duplicates reports duplicate constant",
			settings: map[string]any{"find-duplicates": true},
			src: `package p
const Existing = "already"
const Dup = "already"
`,
			wantContains: []string{"This constant is a duplicate of `Existing` at ", ":2:7"},
			wantCount:    1,
		},
		{
			name:     "deprecated ignore-strings suppresses matching literal",
			settings: map[string]any{"ignore-strings": "hello"},
			src: `package p
func f() {
	a := "hello"
	b := "hello"
	c := "hello"
	_, _, _ = a, b, c
}
`,
			wantCount: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := runGoconstOnSource(t, tc.settings, tc.src)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if len(got) != tc.wantCount {
				t.Fatalf("got %d diagnostics %v, want %d", len(got), got, tc.wantCount)
			}
			joined := strings.Join(got, "\n")
			for _, sub := range tc.wantContains {
				if !strings.Contains(joined, sub) {
					t.Errorf("diagnostics %v missing %q", got, sub)
				}
			}
		})
	}
}
