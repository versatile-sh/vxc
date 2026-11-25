package importpolicy_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const specRoot = "testdata/spec"

var (
	messageRe = regexp.MustCompile(`(?s)^import '(.*?)' is not allowed from list '(.*?)'(?:: (.*))?$`)
	lineDir   = regexp.MustCompile(`(?m)(^|[^/])(//|/\*)line `)
	markers   = map[string]bool{
		"NOTE": true, "expected.txt": true, "expected.json": true, "expected.stderr": true,
		"exit": true, "args": true, "cwd": true, "GITINIT": true, "extra-goroot-dirs": true,
	}
)

type issue struct {
	Linter string `json:"linter"`
	Text   string `json:"text"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Offset int    `json:"offset"`
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func cases(t *testing.T) []string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no spec cases under %s: %v", specRoot, err)
	}
	return dirs
}

func sourceOf(caseDir, rel string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(caseDir, filepath.FromSlash(rel)+".txt"))
	if err != nil {
		return "", false
	}
	return string(b), true
}

func hasLineDirective(t *testing.T, caseDir string) bool {
	t.Helper()
	found := false
	err := filepath.WalkDir(caseDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go.txt") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if lineDir.Match(b) {
			found = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func specLiteralAt(src string, offset int) (string, bool) {
	if offset < 0 || offset >= len(src) {
		return "", false
	}
	start := offset
	for start < len(src) && src[start] != '"' && src[start] != '`' {
		if src[start] == '\n' || src[start] == ';' || src[start] == '(' || src[start] == ')' {
			return "", false
		}
		start++
	}
	if start >= len(src) {
		return "", false
	}
	alias := strings.TrimSpace(src[offset:start])
	if strings.ContainsAny(alias, " \t") {
		return "", false
	}
	quote := src[start]
	for i := start + 1; i < len(src); i++ {
		switch {
		case quote == '"' && src[i] == '\\':
			i++
		case src[i] == quote:
			return src[start : i+1], true
		case src[i] == '\n' && quote == '"':
			return "", false
		}
	}
	return "", false
}

func offsetOf(src string, line, col int) (int, bool) {
	if line < 1 || col < 1 {
		return 0, false
	}
	off := 0
	for n := 1; n < line; n++ {
		i := strings.IndexByte(src[off:], '\n')
		if i < 0 {
			return 0, false
		}
		off += i + 1
	}
	return off + col - 1, true
}

func TestSpecFixturesAndGoldensAgree(t *testing.T) {
	for _, caseDir := range cases(t) {
		name := filepath.Base(caseDir)
		t.Run(name, func(t *testing.T) {
			for _, f := range []string{".golangci.yml", "go.mod.txt", "NOTE", "expected.txt", "exit"} {
				if _, err := os.Stat(filepath.Join(caseDir, f)); err != nil {
					t.Fatalf("missing %s: %v", f, err)
				}
			}
			exit, err := strconv.Atoi(strings.TrimSpace(readFile(t, filepath.Join(caseDir, "exit"))))
			if err != nil || (exit != 0 && exit != 1 && exit != 3) {
				t.Fatalf("exit file is not 0, 1 or 3")
			}
			golden := strings.TrimRight(readFile(t, filepath.Join(caseDir, "expected.txt")), "\n")
			stderr, stderrErr := os.ReadFile(filepath.Join(caseDir, "expected.stderr"))
			jsonRaw, jsonErr := os.ReadFile(filepath.Join(caseDir, "expected.json"))
			switch exit {
			case 0:
				if golden != "" {
					t.Fatal("exit 0 with output")
				}
			case 1:
				if golden == "" || jsonErr != nil {
					t.Fatal("exit 1 wants output and expected.json")
				}
			case 3:
				if golden != "" || stderrErr != nil || len(stderr) == 0 || jsonErr == nil {
					t.Fatal("exit 3 wants empty stdout, a non-empty expected.stderr and no expected.json")
				}
			}
			if exit == 3 {
				return
			}
			var issues []issue
			if jsonErr == nil {
				if err := json.Unmarshal(jsonRaw, &issues); err != nil {
					t.Fatal(err)
				}
			}
			var rebuilt []string
			for _, is := range issues {
				pos := fmt.Sprintf("%s:%d:%d", is.File, is.Line, is.Column)
				if is.Column == 0 {
					pos = fmt.Sprintf("%s:%d", is.File, is.Line)
				}
				rebuilt = append(rebuilt, fmt.Sprintf("%s: %s (%s)", pos, is.Text, is.Linter))
			}
			if strings.Join(rebuilt, "\n") != golden {
				t.Fatalf("expected.json and expected.txt disagree")
			}
			skipPositions := hasLineDirective(t, caseDir)
			for _, is := range issues {
				switch is.Linter {
				case "typecheck":
					continue
				case "depguard":
				default:
					t.Fatalf("unexpected linter %q", is.Linter)
				}
				m := messageRe.FindStringSubmatch(is.Text)
				if m == nil {
					t.Fatalf("message does not match the documented format: %q", is.Text)
				}
				if m[2] != "Main" && m[2] != strings.ToLower(m[2]) {
					t.Fatalf("list name %q is not lower case", m[2])
				}
				if skipPositions {
					continue
				}
				src, ok := sourceOf(caseDir, is.File)
				if !ok {
					t.Fatalf("reported file %s is not in the fixture", is.File)
				}
				off, ok := offsetOf(src, is.Line, is.Column)
				if !ok || off != is.Offset {
					t.Fatalf("offset %d does not match line %d column %d", is.Offset, is.Line, is.Column)
				}
				lit, ok := specLiteralAt(src, off)
				if !ok {
					t.Fatalf("%s:%d:%d does not start an import spec", is.File, is.Line, is.Column)
				}
				if got := strings.Trim(lit, `"`); got != m[1] {
					t.Fatalf("message names %q, the spec at the position has %q", m[1], got)
				}
			}
		})
	}
}

func TestSpecEveryCaseHasANoteAndIsIndexed(t *testing.T) {
	spec := readFile(t, "SPEC.md")
	for _, caseDir := range cases(t) {
		name := filepath.Base(caseDir)
		if strings.TrimSpace(readFile(t, filepath.Join(caseDir, "NOTE"))) == "" {
			t.Errorf("%s: empty NOTE", name)
		}
		if !strings.Contains(spec, "`"+name+"`") {
			t.Errorf("%s: not listed in SPEC.md", name)
		}
	}
}

func TestSpecFixtureTreeHasOnlyKnownFiles(t *testing.T) {
	for _, caseDir := range cases(t) {
		err := filepath.WalkDir(caseDir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(caseDir, p)
			rel = filepath.ToSlash(rel)
			switch {
			case markers[rel], rel == ".golangci.yml", rel == "go.mod.txt", strings.HasSuffix(rel, ".go.txt"):
			case strings.HasSuffix(rel, "/go.mod.txt"), strings.HasSuffix(rel, "golangci.yml"), rel == "notes.txt":
			default:
				t.Errorf("%s: unexpected file %s", filepath.Base(caseDir), rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
