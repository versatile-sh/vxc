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
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

const gosmopolitanSpecRoot = "../rules/nonlatinliteral/testdata/spec"

var gosmopolitanDivergences = map[string]string{
	"08-watch-lowercase":             "#485: an unknown script name is a configuration error with exit 2 (golangci-lint 2.15.0 fails the run at analysis time, exit 3); the message is the same",
	"09-watch-unknown":               "#485: as 08, exit 2 against 3",
	"13-watch-category":              "#485: as 08, exit 2 against 3",
	"14-watch-int":                   "#485: as 08, exit 2 against 3",
	"15-watch-map":                   "#485: a configuration error exits 2, golangci-lint 2.15.0 exits 3 with the same decoding message",
	"21-allow-time-local-yes":        "#485: a configuration error exits 2, golangci-lint 2.15.0 exits 3 with the same ParseBool message",
	"22-allow-time-local-word":       "#485: as 21, exit 2 against 3",
	"23-allow-time-local-list":       "#485: a configuration error exits 2, golangci-lint 2.15.0 exits 3 with the same decoding message",
	"30-escape-hatches-map":          "#485: a configuration error exits 2, golangci-lint 2.15.0 exits 3 with the same decoding message",
	"37-syntax-error":                "#498, #504: golangci-lint prints the compiler's own syntax error plus a header line and runs no linter anywhere; vxlint prints the parser's errors and still runs gosmopolitan in the healthy package",
	"38-type-error":                  "#334: a package that does not load or type-check is a load failure with exit 2 in vxlint; golangci-lint prints typecheck issues, exit 1, and runs gosmopolitan nowhere",
	"39-not-enabled":                 "#517: settings without the linter enabled run nothing and exit 0; golangci-lint 2.15.0 exits 3 with no linters enabled",
	"44-watch-empty-string":          "#485: as 08, exit 2 against 3",
	"49-allow-time-local-string-hex": "#485: as 21, exit 2 against 3",
	"50-type-error-only":             "#334: golangci-lint reports only the typecheck issue (with a header line) and gosmopolitan nowhere, not even in the healthy sibling package; vxlint reports the sibling's gosmopolitan findings",
	"51-unresolved-import-only":      "#334: as 38, a load failure with exit 2 against typecheck issues and exit 1",
}

var gosmopolitanFailures = map[string]string{
	"09-watch-unknown":         "invalid Unicode script name: Klingon",
	"21-allow-time-local-yes":  "strconv.ParseBool",
	"23-allow-time-local-list": "expected type 'bool'",
}

var (
	gosmopolitanRep  = regexp.MustCompile(`\{\{rep (\S+?) (\d+)\}\}`)
	gosmopolitanByte = regexp.MustCompile(`\{\{byte ([0-9a-f]{2})\}\}`)
)

type gosmopolitanFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func gosmopolitanExpand(src string) string {
	src = gosmopolitanRep.ReplaceAllStringFunc(src, func(m string) string {
		g := gosmopolitanRep.FindStringSubmatch(m)
		n, _ := strconv.Atoi(g[2])
		return strings.Repeat(g[1], n)
	})
	return gosmopolitanByte.ReplaceAllStringFunc(src, func(m string) string {
		n, _ := strconv.ParseUint(gosmopolitanByte.FindStringSubmatch(m)[1], 16, 8)
		return string([]byte{byte(n)})
	})
}

func gosmopolitanMaterialise(t *testing.T, caseDir string) string {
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
		return os.WriteFile(target, []byte(gosmopolitanExpand(string(data))), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func gosmopolitanRun(t *testing.T, tree string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(tree)
	var out, errOut bytes.Buffer
	code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []gosmopolitanFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	if code != 0 && code != 1 {
		return "", code, errOut.String()
	}
	var b strings.Builder
	for _, f := range found {
		if f.Rule != "gosmopolitan" && f.Rule != "typecheck" {
			t.Fatalf("finding rule %q, want gosmopolitan or typecheck", f.Rule)
		}
		fmt.Fprintf(&b, "%s:%d:%d: %s (%s)\n", filepath.ToSlash(f.File), f.Line, f.Col, f.Message, f.Rule)
	}
	if len(found) > 0 {
		code = 1
	}
	return b.String(), code, errOut.String()
}

func TestGosmopolitanGoldens(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the typed host on every spec case")
	}
	entries, err := os.ReadDir(gosmopolitanSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(gosmopolitanSpecRoot)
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
			got, exit, stderr := gosmopolitanRun(t, gosmopolitanMaterialise(t, filepath.Join(abs, name)))
			same := got == want && exit == wantExit
			if cause, ok := gosmopolitanFailures[name]; ok && !strings.Contains(stderr, cause) {
				t.Fatalf("stderr %q does not name the cause %q", stderr, cause)
			}
			why, divergent := gosmopolitanDivergences[name]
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
	if cases != 52 {
		t.Fatalf("%d spec cases, want 52", cases)
	}
	t.Logf("%d of %d cases match byte for byte, %d documented divergences", passed, cases, len(gosmopolitanDivergences))
}
