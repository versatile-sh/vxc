package fileheader_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const specRoot = "testdata/spec"

var messages = []*regexp.Regexp{
	regexp.MustCompile(`^Missed header for check$`),
	regexp.MustCompile(`(?s)^Actual: .*\nExpected:.*$`),
	regexp.MustCompile(`(?s)^Expected:.*, Actual: .*$`),
	regexp.MustCompile(`(?s)^Missed string: .*$`),
	regexp.MustCompile(`(?s)^Unexpected string: .*$`),
	regexp.MustCompile(`(?s)^Pattern .* doesn't match\.$`),
}

type fix struct {
	Pos int    `json:"pos"`
	End int    `json:"end"`
	New string `json:"new"`
}

type issue struct {
	Linter string `json:"linter"`
	Text   string `json:"text"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Offset int    `json:"offset"`
	Fixes  []fix  `json:"fixes"`
}

func render(i issue) string {
	pos := fmt.Sprintf("%s:%d", i.File, i.Line)
	if i.Column > 0 {
		pos += ":" + strconv.Itoa(i.Column)
	}
	return pos + ": " + strings.TrimRight(i.Text, " \t\n") + " (" + i.Linter + ")"
}

func lineCol(src []byte, off int) (int, int) {
	line, col := 1, 1
	for _, b := range src[:off] {
		if b == '\n' {
			line, col = line+1, 1
			continue
		}
		col++
	}
	return line, col
}

func TestSpecFixturesAndGoldensAgree(t *testing.T) {
	cases, err := filepath.Glob(filepath.Join(specRoot, "[0-9]*"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no spec cases under %s: %v", specRoot, err)
	}
	for _, caseDir := range cases {
		name := filepath.Base(caseDir)
		t.Run(name, func(t *testing.T) {
			if y, err := os.ReadFile(filepath.Join(caseDir, "year")); err == nil && strings.TrimSpace(string(y)) != strconv.Itoa(time.Now().Year()) && os.Getenv("VXC_SKIP_CLOCK_PINNED") != "" {
				t.Skipf("golden pinned to %s, the peer reads the clock and it is %d", strings.TrimSpace(string(y)), time.Now().Year())
			}
			for _, f := range []string{".golangci.yml", "go.mod.txt", "NOTE", "expected.txt", "exit"} {
				if _, err := os.Stat(filepath.Join(caseDir, f)); err != nil {
					t.Fatalf("missing %s: %v", f, err)
				}
			}
			exitRaw, _ := os.ReadFile(filepath.Join(caseDir, "exit"))
			exit, err := strconv.Atoi(strings.TrimSpace(string(exitRaw)))
			if err != nil || exit < 0 || exit > 3 {
				t.Fatalf("exit file %q is not 0 to 3", exitRaw)
			}
			golden, _ := os.ReadFile(filepath.Join(caseDir, "expected.txt"))
			stderr, stderrErr := os.ReadFile(filepath.Join(caseDir, "expected.stderr"))
			switch exit {
			case 0:
				if len(golden) != 0 {
					t.Fatal("exit 0 with output")
				}
			case 1:
				if len(golden) == 0 {
					t.Fatal("exit 1 with empty output")
				}
			default:
				if len(golden) != 0 || stderrErr != nil || len(stderr) == 0 {
					t.Fatalf("exit %d wants empty stdout and a non-empty expected.stderr", exit)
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
			var text strings.Builder
			for _, i := range js {
				text.WriteString(render(i) + "\n")
			}
			if text.String() != string(golden) {
				t.Fatalf("expected.json renders to\n%s\nexpected.txt is\n%s", text.String(), golden)
			}
			seen := map[string]bool{}
			for _, i := range js {
				if i.Linter == "typecheck" {
					continue
				}
				if i.Linter != "goheader" {
					t.Fatalf("unexpected linter %q", i.Linter)
				}
				if seen[i.File] {
					t.Fatalf("more than one goheader issue in %s", i.File)
				}
				seen[i.File] = true
				if i.Text == "Missed header for check" && (i.Line != 1 || i.Column != 1) {
					t.Fatalf("%s: Missed header must be at 1:1", i.File)
				}
				known := false
				for _, m := range messages {
					known = known || m.MatchString(i.Text)
				}
				if !known {
					t.Fatalf("unknown goheader message: %q", i.Text)
				}
				src, err := os.ReadFile(filepath.Join(caseDir, filepath.FromSlash(i.File)+".txt"))
				if err != nil {
					t.Fatalf("reported file is not in the fixture: %s", i.File)
				}
				if i.Offset < 0 || i.Offset > len(src) {
					t.Fatalf("offset %d out of range in %s", i.Offset, i.File)
				}
				if l, c := lineCol(src, i.Offset); l != i.Line || c != i.Column {
					t.Fatalf("%s: offset %d is %d:%d, reported %d:%d", i.File, i.Offset, l, c, i.Line, i.Column)
				}
				if len(i.Fixes) > 1 {
					t.Fatalf("%s: want at most one suggested fix, got %d", i.File, len(i.Fixes))
				}
				if len(i.Fixes) == 0 {
					continue
				}
				f := i.Fixes[0]
				if f.Pos != 0 || f.End < 0 || f.End > len(src) {
					t.Fatalf("%s: fix range %d-%d does not start the file", i.File, f.Pos, f.End)
				}
				if !strings.HasPrefix(f.New, "/*\n") {
					for _, l := range strings.Split(strings.TrimRight(f.New, "\n"), "\n") {
						if !strings.HasPrefix(l, "//") {
							t.Fatalf("%s: fix line %q is neither a // comment nor inside a /* block", i.File, l)
						}
					}
				}
				missed := i.Text == "Missed header for check"
				if missed != (f.End == 0) {
					t.Fatalf("%s: an insertion (end 0) must go with Missed header only", i.File)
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
