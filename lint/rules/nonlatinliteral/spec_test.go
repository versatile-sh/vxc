package nonlatinliteral_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

const (
	specRoot  = "testdata/spec"
	localText = "usage of time.Local"
)

var (
	issueLine = regexp.MustCompile(`^(.+?):(\d+):(\d+): (.*) \(gosmopolitan\)$`)
	scriptMsg = regexp.MustCompile(`^string literal contains rune in (\w+) script$`)
)

type issue struct {
	Linter string `json:"linter"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Text   string `json:"text"`
}

func source(t *testing.T, caseDir, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(caseDir, filepath.FromSlash(rel)+".txt"))
	if err != nil {
		t.Fatalf("reported file is not in the fixture: %s", rel)
	}
	return data
}

func checkPosition(t *testing.T, caseDir, l string) {
	t.Helper()
	m := issueLine.FindStringSubmatch(l)
	if m == nil {
		t.Fatalf("golden line does not match the output format: %q", l)
	}
	lineNo, _ := strconv.Atoi(m[2])
	col, _ := strconv.Atoi(m[3])
	lines := strings.Split(string(source(t, caseDir, m[1])), "\n")
	if lineNo < 1 || lineNo > len(lines) {
		t.Fatalf("line out of range: %q", l)
	}
	text := lines[lineNo-1]
	if col < 1 || col > len(text) {
		t.Fatalf("byte column out of range: %q", l)
	}
	at := text[col-1:]
	if m[4] == localText {
		if !strings.HasPrefix(at, "Local") {
			t.Fatalf("time.Local issue does not point at Local: %q", l)
		}
		return
	}
	g := scriptMsg.FindStringSubmatch(m[4])
	if g == nil {
		t.Fatalf("unknown gosmopolitan message: %q", m[4])
	}
	table, ok := unicode.Scripts[g[1]]
	if !ok {
		t.Fatalf("message names an unknown script: %q", l)
	}
	r, _ := utf8.DecodeRuneInString(at)
	if !unicode.Is(table, r) {
		t.Fatalf("rune %q at the reported column is not %s: %q", r, g[1], l)
	}
}

func TestSpecFixturesAndGoldensAgree(t *testing.T) {
	cases, err := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no spec cases under %s: %v", specRoot, err)
	}
	for _, caseDir := range cases {
		t.Run(filepath.Base(caseDir), func(t *testing.T) {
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
			out := strings.TrimRight(string(goldenRaw), "\n")
			var own []string
			for _, l := range strings.Split(out, "\n") {
				if strings.HasSuffix(l, " (gosmopolitan)") {
					own = append(own, l)
				}
			}
			stderr, stderrErr := os.ReadFile(filepath.Join(caseDir, "expected.stderr"))
			switch exit {
			case 0:
				if out != "" {
					t.Fatal("exit 0 with output")
				}
			case 1:
				if out == "" {
					t.Fatal("exit 1 with empty output")
				}
			case 3:
				if out != "" || stderrErr != nil || len(stderr) == 0 {
					t.Fatal("exit 3 wants empty stdout and a non-empty expected.stderr")
				}
				return
			}
			if exit != 1 {
				return
			}
			raw, err := os.ReadFile(filepath.Join(caseDir, "expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			var js []issue
			if err := json.Unmarshal(raw, &js); err != nil {
				t.Fatal(err)
			}
			var jsOwn []issue
			for _, i := range js {
				if i.Linter == "gosmopolitan" {
					jsOwn = append(jsOwn, i)
				}
			}
			if len(jsOwn) != len(own) {
				t.Fatalf("expected.json has %d gosmopolitan issues, expected.txt %d", len(jsOwn), len(own))
			}
			for k, l := range own {
				want := jsOwn[k].File + ":" + strconv.Itoa(jsOwn[k].Line) + ":" + strconv.Itoa(jsOwn[k].Column) + ": " + jsOwn[k].Text + " (gosmopolitan)"
				if l != want {
					t.Fatalf("text and json disagree: %q vs %q", l, want)
				}
				checkPosition(t, caseDir, l)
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
