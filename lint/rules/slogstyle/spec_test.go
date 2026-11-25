package slogstyle_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const specRoot = "testdata/spec"

var (
	issueLine = regexp.MustCompile(`^(.+?):(\d+)(?::(\d+))?: (.*) \((sloglint|typecheck)\)$`)
	messages  = []*regexp.Regexp{
		regexp.MustCompile(`^key-value pairs and attributes should not be mixed$`),
		regexp.MustCompile(`^attributes should not be used$`),
		regexp.MustCompile(`^key-value pairs should not be used$`),
		regexp.MustCompile(`^arguments should be put on separate lines$`),
		regexp.MustCompile(`^default logger should not be used$`),
		regexp.MustCompile(`^global logger should not be used$`),
		regexp.MustCompile(`^(Info|Debug|Warn|Error)Context should be used instead$`),
		regexp.MustCompile(`^message should be a string literal or a constant$`),
		regexp.MustCompile(`^message should be (lowercased|capitalized)$`),
		regexp.MustCompile(`^the ".*" key should be a constant$`),
		regexp.MustCompile(`^keys should be written in (snake_case|kebab-case|camelCase|PascalCase)$`),
		regexp.MustCompile(`^the ".*" key is forbidden and should not be used$`),
		regexp.MustCompile(`^the ".*" key is not allowed and should not be used$`),
		regexp.MustCompile(`^use slog\.DiscardHandler instead$`),
	}
	caseNames = map[string]string{"snake": "snake_case", "kebab": "kebab-case", "camel": "camelCase", "pascal": "PascalCase"}
	lineDir   = regexp.MustCompile(`(?m)^(//|/\*)line `)
)

type issue struct {
	Linter string `json:"linter"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Text   string `json:"text"`
}

func setting(config, key string) (string, bool) {
	m := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(key) + `:[ \t]*(.*?)[ \t]*$`).FindStringSubmatch(config)
	if m == nil {
		return "", false
	}
	return strings.Trim(m[1], `"'`), true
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

func known(msg string) bool {
	for _, re := range messages {
		if re.MatchString(msg) {
			return true
		}
	}
	return false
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
			cfgRaw, _ := os.ReadFile(filepath.Join(caseDir, ".golangci.yml"))
			cfg := string(cfgRaw)
			if exit != 3 {
				var js []issue
				raw, err := os.ReadFile(filepath.Join(caseDir, "expected.json"))
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(raw, &js); err != nil {
					t.Fatal(err)
				}
				slogJSON, slogText := 0, 0
				for _, i := range js {
					if i.Linter == "sloglint" {
						slogJSON++
					}
				}
				for _, l := range golden {
					if strings.HasSuffix(l, " (sloglint)") {
						slogText++
					}
				}
				if slogJSON != slogText {
					t.Fatalf("expected.json has %d sloglint issues, expected.txt %d", slogJSON, slogText)
				}
			}
			if exit != 1 {
				return
			}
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
			style, _ := setting(cfg, "msg-style")
			naming, _ := setting(cfg, "key-naming-case")
			forbidden := cfg[max(strings.Index(cfg, "forbidden-keys:"), 0):]
			sawTypecheck := strings.Contains(string(goldenRaw), "(typecheck)")
			for _, l := range golden {
				if !strings.HasSuffix(l, " (sloglint)") {
					if !sawTypecheck {
						t.Fatalf("output line that is not a sloglint issue and no typecheck error: %q", l)
					}
					continue
				}
				m := issueLine.FindStringSubmatch(l)
				if m == nil {
					t.Fatalf("golden line does not match the output format: %q", l)
				}
				if !known(m[4]) {
					t.Fatalf("unknown sloglint message: %q", l)
				}
				if sawTypecheck {
					t.Fatalf("sloglint issue next to a type or syntax error: %q", l)
				}
				if hasLineDirective {
					continue
				}
				line, _ := strconv.Atoi(m[2])
				col := 1
				if m[3] != "" {
					col, _ = strconv.Atoi(m[3])
				}
				data, err := os.ReadFile(filepath.Join(tree, filepath.FromSlash(m[1])))
				if err != nil {
					t.Fatalf("reported file is not in the fixture: %q", l)
				}
				lines := strings.Split(string(data), "\n")
				if line < 1 || line > len(lines) {
					t.Fatalf("line out of range: %q", l)
				}
				if col < 1 || col > len(lines[line-1])+1 {
					t.Fatalf("column out of range: %q", l)
				}
				if g := regexp.MustCompile(`^keys should be written in (.*)$`).FindStringSubmatch(m[4]); g != nil && g[1] != caseNames[naming] {
					t.Fatalf("naming case %q differs from configured %q: %q", g[1], naming, l)
				}
				if g := regexp.MustCompile(`^message should be (lowercased|capitalized)$`).FindStringSubmatch(m[4]); g != nil && g[1] != style {
					t.Fatalf("message style %q differs from configured %q: %q", g[1], style, l)
				}
				if g := regexp.MustCompile(`^the "(.*)" key is forbidden`).FindStringSubmatch(m[4]); g != nil && !strings.Contains(forbidden, g[1]) {
					t.Fatalf("key %q is not in forbidden-keys %q: %q", g[1], forbidden, l)
				}
				if regexp.MustCompile(`is not allowed and should`).MatchString(m[4]) && !strings.Contains(cfg, "allowed-keys:") {
					t.Fatalf("not-allowed message without allowed-keys: %q", l)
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
