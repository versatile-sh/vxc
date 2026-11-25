package declgroups_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const specRoot = "testdata/spec"

var (
	issueLine   = regexp.MustCompile(`^(.+?):(\d+)(?::(\d+))?: (.*) \((grouper|typecheck)\)$`)
	groupingMsg = regexp.MustCompile(`^should only use grouped (global )?'(import|const|type|var)' declarations$`)
	singleMsg   = regexp.MustCompile(`^should only use a single (global )?'(import|const|type|var)' declaration, (\d+) found$`)
	relatedMsg  = "grouper(related information): found here"
	lineDir     = regexp.MustCompile(`(?m)^(//|/\*)line `)
	settingRe   = func(key string) *regexp.Regexp {
		return regexp.MustCompile(`(?m)^\s+` + key + `:[ \t]*(.*?)[ \t]*$`)
	}
	tokens = map[string]token.Token{"import": token.IMPORT, "const": token.CONST, "type": token.TYPE, "var": token.VAR}
)

type issue struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Text   string `json:"text"`
}

func materialise(t *testing.T, caseDir string) string {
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
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func settingOff(config, key string) bool {
	m := settingRe(key).FindStringSubmatch(config)
	return m == nil || m[1] == "false"
}

func countTopLevel(t *testing.T, path, kind string) int {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	n := 0
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == tokens[kind] {
			n++
		}
	}
	return n
}

func TestSpecFixturesAndGoldensAgree(t *testing.T) {
	cases, err := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no spec cases under %s: %v", specRoot, err)
	}
	for _, caseDir := range cases {
		name := filepath.Base(caseDir)
		t.Run(name, func(t *testing.T) {
			for _, f := range []string{".golangci.yml", "go.mod.txt", "NOTE", "expected.txt", "exit"} {
				if _, err := os.Stat(filepath.Join(caseDir, f)); err != nil {
					t.Fatalf("missing %s: %v", f, err)
				}
			}
			exitRaw, _ := os.ReadFile(filepath.Join(caseDir, "exit"))
			exit, err := strconv.Atoi(strings.TrimSpace(string(exitRaw)))
			if err != nil || (exit != 0 && exit != 1 && exit != 3) {
				t.Fatalf("exit file %q is not 0, 1 or 3", exitRaw)
			}
			goldenRaw, _ := os.ReadFile(filepath.Join(caseDir, "expected.txt"))
			golden := strings.Split(strings.TrimRight(string(goldenRaw), "\n"), "\n")
			if len(golden) == 1 && golden[0] == "" {
				golden = nil
			}
			stderr, stderrErr := os.ReadFile(filepath.Join(caseDir, "expected.stderr"))
			switch exit {
			case 0:
				if len(golden) != 0 {
					t.Fatalf("exit 0 with %d output lines", len(golden))
				}
			case 1:
				if len(golden) == 0 {
					t.Fatal("exit 1 with empty output")
				}
			case 3:
				if len(golden) != 0 || stderrErr != nil || len(stderr) == 0 {
					t.Fatal("exit 3 wants empty stdout and a non-empty expected.stderr")
				}
			}
			if exit != 1 {
				return
			}
			var js []issue
			raw, err := os.ReadFile(filepath.Join(caseDir, "expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &js); err != nil {
				t.Fatal(err)
			}
			if len(js) != len(golden) {
				t.Fatalf("expected.json has %d issues, expected.txt %d", len(js), len(golden))
			}
			cfgRaw, _ := os.ReadFile(filepath.Join(caseDir, ".golangci.yml"))
			cfg := string(cfgRaw)
			tree := materialise(t, caseDir)
			hasLineDirective := false
			_ = filepath.WalkDir(tree, func(p string, d os.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					if b, e := os.ReadFile(p); e == nil && lineDir.Match(b) {
						hasLineDirective = true
					}
				}
				return nil
			})
			for i, l := range golden {
				m := issueLine.FindStringSubmatch(l)
				if m == nil {
					t.Fatalf("golden line does not match the output format: %q", l)
				}
				if m[5] == "typecheck" {
					continue
				}
				if js[i].Text != m[4] || js[i].File != m[1] || strconv.Itoa(js[i].Line) != m[2] {
					t.Fatalf("expected.json entry %d %+v disagrees with %q", i, js[i], l)
				}
				kind, form := "", ""
				switch {
				case m[4] == relatedMsg:
				case groupingMsg.MatchString(m[4]):
					g := groupingMsg.FindStringSubmatch(m[4])
					kind, form = g[2], "grouping"
					if (g[1] == "") != (kind == "import") {
						t.Fatalf("'global' must appear for every kind but import: %q", l)
					}
				case singleMsg.MatchString(m[4]):
					g := singleMsg.FindStringSubmatch(m[4])
					kind, form = g[2], "single"
					if (g[1] == "") != (kind == "import") {
						t.Fatalf("'global' must appear for every kind but import: %q", l)
					}
				default:
					t.Fatalf("unknown grouper message: %q", m[4])
				}
				if kind != "" {
					key := kind + "-require-grouping"
					if form == "single" {
						key = kind + "-require-single-" + kind
					}
					if settingOff(cfg, key) {
						t.Fatalf("%s reported while %s is off: %q", form, key, l)
					}
				}
				if hasLineDirective {
					continue
				}
				path := filepath.Join(tree, filepath.FromSlash(m[1]))
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("reported file is not in the fixture: %q", l)
				}
				lines := strings.Split(string(data), "\n")
				line, _ := strconv.Atoi(m[2])
				col, _ := strconv.Atoi(m[3])
				if line < 1 || line > len(lines) || col < 1 || col > len(lines[line-1]) {
					t.Fatalf("position out of range: %q", l)
				}
				at := lines[line-1][col-1:]
				if kind == "" {
					if !regexp.MustCompile(`^(import|const|type|var)\b`).MatchString(at) {
						t.Fatalf("related line does not point at a declaration keyword: %q", l)
					}
					continue
				}
				if !strings.HasPrefix(at, kind) {
					t.Fatalf("issue does not point at a %s keyword: %q", kind, l)
				}
				if form == "single" {
					want := countTopLevel(t, path, kind)
					if g := singleMsg.FindStringSubmatch(m[4]); g[3] != strconv.Itoa(want) {
						t.Fatalf("reported %s found, recount %d: %q", g[3], want, l)
					}
				}
			}
		})
	}
}

func TestSpecEveryCaseHasANote(t *testing.T) {
	notes, _ := filepath.Glob(filepath.Join(specRoot, "[0-9]*", "NOTE"))
	cases, _ := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	if len(notes) != len(cases) {
		t.Fatalf("%d cases, %d notes", len(cases), len(notes))
	}
}

func TestSpecNamesEveryCase(t *testing.T) {
	spec, err := os.ReadFile("SPEC.md")
	if err != nil {
		t.Fatal(err)
	}
	cases, _ := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	for _, c := range cases {
		if !strings.Contains(string(spec), filepath.Base(c)) {
			t.Errorf("SPEC.md does not name case %s", filepath.Base(c))
		}
	}
}
