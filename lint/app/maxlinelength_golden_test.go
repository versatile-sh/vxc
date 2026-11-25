package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

var lllDivergences = map[string]string{
	"26-syntax-error": "a file that does not parse is a vxlint load error (stderr, exit 2) for that file only; golangci-lint prints it as a typecheck issue and runs no linter anywhere (#504)",
	"28-invalid-utf8": "invalid UTF-8 is a vxlint load error (stderr, exit 2); golangci-lint prints typecheck issues and runs no linter (#504)",
	"49-not-enabled":  "a config that enables nothing is a clean vxlint run (exit 0); golangci-lint fails with no linters enabled (exit 3) (#470)",
}

var lllFailures = map[string]string{
	"08-tab-width-negative":       "tab-width is -3",
	"35-scanner-limit-fatal":      "line 2 with line-length 65536",
	"40-scanner-limit-first-line": "65536 bytes golangci-lint's lll reads: line 1",
	"44-config-bad-type":          "cannot parse 'linters.settings.lll.line-length' as int",
	"45-config-bad-tab":           "cannot parse 'linters.settings.lll.tab-width' as int",
}

type lllFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

const lllSpecRoot = "../rules/maxlinelength/testdata/spec"

var (
	lllMacroRep  = regexp.MustCompile(`\{\{rep (\S+?) (\d+)\}\}`)
	lllMacroByte = regexp.MustCompile(`\{\{byte ([0-9a-f]{2})\}\}`)
)

func expandLll(src []byte) []byte {
	s := lllMacroRep.ReplaceAllStringFunc(string(src), func(m string) string {
		g := lllMacroRep.FindStringSubmatch(m)
		n, _ := strconv.Atoi(g[2])
		return strings.Repeat(g[1], n)
	})
	s = lllMacroByte.ReplaceAllStringFunc(s, func(m string) string {
		b, _ := strconv.ParseUint(lllMacroByte.FindStringSubmatch(m)[1], 16, 8)
		return string([]byte{byte(b)})
	})
	return []byte(s)
}

func materialiseLll(t *testing.T, caseDir string) string {
	t.Helper()
	out := t.TempDir()
	skip := map[string]bool{"NOTE": true, "expected.txt": true, "expected.json": true, "expected.stderr": true, "exit": true}
	err := filepath.WalkDir(caseDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(caseDir, p)
		rel = filepath.ToSlash(rel)
		if skip[rel] {
			return nil
		}
		dest := rel
		switch {
		case rel == "go.mod.txt":
			dest = "go.mod"
		case strings.HasSuffix(rel, ".go.txt"):
			dest = strings.TrimSuffix(rel, ".txt")
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		target := filepath.Join(out, filepath.FromSlash(dest))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, expandLll(data), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func runLllVxlint(t *testing.T, dir string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := app.Tool{}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "."}, &out, &errOut)
	var found []lllFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	var b strings.Builder
	for _, f := range found {
		b.WriteString(filepath.ToSlash(f.File) + ":" + strconv.Itoa(f.Line))
		if f.Col != 0 {
			b.WriteString(":" + strconv.Itoa(f.Col))
		}
		fmt.Fprintf(&b, ": %s (lll)\n", f.Message)
	}
	if code == 2 {
		code = 3
	}
	return b.String(), code, errOut.String()
}

func TestMaxLineLengthGoldens(t *testing.T) {
	cases, _ := filepath.Glob(filepath.Join(lllSpecRoot, "[0-9]*"))
	abs, err := filepath.Abs(lllSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	passed := 0
	for _, caseDir := range cases {
		name := filepath.Base(caseDir)
		t.Run(name, func(t *testing.T) {
			want, _ := os.ReadFile(filepath.Join(abs, name, "expected.txt"))
			exitRaw, _ := os.ReadFile(filepath.Join(abs, name, "exit"))
			wantExit, _ := strconv.Atoi(strings.TrimSpace(string(exitRaw)))
			tree := materialiseLll(t, filepath.Join(abs, name))
			got, exit, stderr := runLllVxlint(t, tree)
			same := got == string(want) && exit == wantExit
			if cause, ok := lllFailures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := lllDivergences[name]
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
	t.Logf("%d of %d cases match byte for byte, %d documented lllDivergences", passed, len(cases), len(lllDivergences))
}
