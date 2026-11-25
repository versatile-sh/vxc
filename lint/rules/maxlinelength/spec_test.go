package maxlinelength_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

const specRoot = "testdata/spec"

var (
	macroRep  = regexp.MustCompile(`\{\{rep (\S+?) (\d+)\}\}`)
	macroByte = regexp.MustCompile(`\{\{byte ([0-9a-f]{2})\}\}`)
	issueLine = regexp.MustCompile(`^(.+?):(\d+)(?::(\d+))?: (.*) \((lll|typecheck)\)$`)
	lengthMsg = regexp.MustCompile(`^The line is (\d+) characters long, which exceeds the maximum of (-?\d+) characters\.$`)
	longMsg   = "line is more than 65536 characters"
	lineDir   = regexp.MustCompile(`(?m)^(//|/\*)line `)
	settingRe = func(key string) *regexp.Regexp {
		return regexp.MustCompile(`(?m)^\s+` + key + `:[ \t]*(.*?)[ \t]*$`)
	}
)

type issue struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Text   string `json:"text"`
}

func expand(src []byte) []byte {
	s := macroRep.ReplaceAllStringFunc(string(src), func(m string) string {
		g := macroRep.FindStringSubmatch(m)
		n, _ := strconv.Atoi(g[2])
		return strings.Repeat(g[1], n)
	})
	s = macroByte.ReplaceAllStringFunc(s, func(m string) string {
		b, _ := strconv.ParseUint(macroByte.FindStringSubmatch(m)[1], 16, 8)
		return string([]byte{byte(b)})
	})
	return []byte(s)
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
		return os.WriteFile(target, expand(data), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func setting(config, key string, def int64) (int64, bool) {
	m := settingRe(key).FindStringSubmatch(config)
	if m == nil || m[1] == "" || m[1] == "null" {
		return def, true
	}
	v := strings.Trim(strings.Trim(m[1], `"`), "'")
	if m[1] == "true" {
		return 1, true
	}
	if v == "" {
		return 0, true
	}
	if i := strings.IndexByte(v, '.'); i >= 0 {
		v = v[:i]
	}
	n, err := strconv.ParseInt(v, 0, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func measure(line []byte, tabWidth int64) int64 {
	line = []byte(strings.TrimSuffix(string(line), "\r"))
	tabs := int64(strings.Count(string(line), "\t"))
	return int64(utf8.RuneCount(line)) - tabs + tabs*tabWidth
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
			if exit == 1 {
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
			}
			if exit != 1 {
				return
			}
			cfgRaw, _ := os.ReadFile(filepath.Join(caseDir, ".golangci.yml"))
			cfg := string(cfgRaw)
			maxLen, maxOK := setting(cfg, "line-length", 120)
			tabWidth, tabOK := setting(cfg, "tab-width", 1)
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
			for _, l := range golden {
				m := issueLine.FindStringSubmatch(l)
				if m == nil {
					t.Fatalf("golden line does not match the output format: %q", l)
				}
				if m[5] == "typecheck" {
					continue
				}
				line, _ := strconv.Atoi(m[2])
				if m[3] != "" && m[3] != "1" && !hasLineDirective {
					t.Fatalf("column other than 1 without a line directive: %q", l)
				}
				if hasLineDirective {
					continue
				}
				data, err := os.ReadFile(filepath.Join(tree, filepath.FromSlash(m[1])))
				if err != nil {
					t.Fatalf("reported file is not in the fixture: %q", l)
				}
				lines := strings.Split(string(data), "\n")
				if line < 1 || line > len(lines) {
					t.Fatalf("line out of range: %q", l)
				}
				if m[4] == longMsg {
					continue
				}
				g := lengthMsg.FindStringSubmatch(m[4])
				if g == nil {
					t.Fatalf("unknown lll message: %q", m[4])
				}
				if maxOK && g[2] != strconv.FormatInt(maxLen, 10) {
					t.Fatalf("maximum %s differs from configured %d: %q", g[2], maxLen, l)
				}
				if tabOK {
					want := measure([]byte(lines[line-1]), tabWidth)
					if g[1] != strconv.FormatInt(want, 10) {
						t.Fatalf("reported length %s, recount %d: %q", g[1], want, l)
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
