package blankassign_test

import (
	"fmt"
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
	findingLine = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+): declaration has (\d+) blank identifiers \(dogsled\)$`)
	summaryLine = regexp.MustCompile(`^(\d+) issues:$`)
	countLine   = regexp.MustCompile(`(?m)^\* dogsled: (\d+)$`)
	maxSetting  = regexp.MustCompile(`(?m)^\s+max-blank-identifiers:\s*(-?\d+)\s*$`)
)

type finding struct {
	file      string
	line, col int
	blanks    int
	source    string
}

func caseDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(specRoot)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) == 0 {
		t.Fatal("no spec cases")
	}
	return dirs
}

func read(t *testing.T, parts ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(parts ...string) bool {
	_, err := os.Stat(filepath.Join(parts...))
	return err == nil
}

func parseFindings(t *testing.T, golden string) (findings []finding, total int) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(golden, "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		if m := findingLine.FindStringSubmatch(lines[i]); m != nil {
			f := finding{file: m[1]}
			f.line, _ = strconv.Atoi(m[2])
			f.col, _ = strconv.Atoi(m[3])
			f.blanks, _ = strconv.Atoi(m[4])
			if i+2 >= len(lines) {
				t.Fatalf("finding %q has no source line and caret", lines[i])
			}
			f.source = lines[i+1]
			findings = append(findings, f)
			i += 2
			continue
		}
		if m := summaryLine.FindStringSubmatch(lines[i]); m != nil {
			total, _ = strconv.Atoi(m[1])
		}
	}
	return findings, total
}

func sourcePath(dir, name string) string {
	p := filepath.Join(specRoot, dir, filepath.FromSlash(name))
	if exists(p) {
		return p
	}
	return p + ".txt"
}

func TestEveryCaseHasItsFiles(t *testing.T) {
	for _, name := range caseDirs(t) {
		t.Run(name, func(t *testing.T) {
			for _, f := range []string{"go.mod", ".golangci.yml", "stdout.golden", "exit.golden"} {
				if !exists(specRoot, name, f) {
					t.Errorf("missing %s", f)
				}
			}
			exit := strings.TrimSpace(read(t, specRoot, name, "exit.golden"))
			if exit != "0" && exit != "1" && exit != "3" {
				t.Fatalf("exit.golden = %q, want 0, 1 or 3", exit)
			}
			if got := exists(specRoot, name, "stderr.golden"); got != (exit == "3") {
				t.Errorf("stderr.golden present = %v with exit %s", got, exit)
			}
			cfg := read(t, specRoot, name, ".golangci.yml")
			for _, want := range []string{"enable:\n    - dogsled", "max-issues-per-linter: 0", "max-same-issues: 0", "uniq-by-line: false", "path: stdout"} {
				if !strings.Contains(cfg, want) {
					t.Errorf(".golangci.yml lacks %q", want)
				}
			}
		})
	}
}

func TestGoldensAgreeWithTheSources(t *testing.T) {
	for _, name := range caseDirs(t) {
		t.Run(name, func(t *testing.T) {
			golden := read(t, specRoot, name, "stdout.golden")
			exit := strings.TrimSpace(read(t, specRoot, name, "exit.golden"))
			findings, total := parseFindings(t, golden)
			if exit == "0" && (len(findings) != 0 || golden != "0 issues.\n") {
				t.Errorf("exit 0 with stdout %q", golden)
			}
			if exit == "3" && golden != "" {
				t.Errorf("exit 3 with stdout %q", golden)
			}
			if exit == "1" {
				if total == 0 {
					t.Fatalf("exit 1 without a summary: %q", golden)
				}
				if m := countLine.FindStringSubmatch(golden[strings.Index(golden, "issues:"):]); len(findings) > 0 && (m == nil || m[1] != strconv.Itoa(len(findings))) {
					t.Errorf("per-linter count does not match %d findings", len(findings))
				}
				lintTotal := len(findings)
				if strings.Contains(golden, "(typecheck)") {
					lintTotal = 0
				}
				if lintTotal != 0 && total != lintTotal {
					t.Errorf("summary says %d issues, golden holds %d", total, lintTotal)
				}
			}
			for i := 1; i < len(findings); i++ {
				a, b := findings[i-1], findings[i]
				if a.file > b.file || a.file == b.file && (a.line > b.line || a.line == b.line && a.col > b.col) {
					t.Errorf("findings out of order: %s:%d:%d before %s:%d:%d", a.file, a.line, a.col, b.file, b.line, b.col)
				}
			}
			limit, plainInt := 2, false
			if m := maxSetting.FindStringSubmatch(read(t, specRoot, name, ".golangci.yml")); m != nil {
				v, err := strconv.Atoi(m[1])
				limit, plainInt = v, err == nil
			}
			for _, f := range findings {
				checkFinding(t, name, f, limit, plainInt)
			}
		})
	}
}

func checkFinding(t *testing.T, dir string, f finding, limit int, plainInt bool) {
	t.Helper()
	path := sourcePath(dir, f.file)
	src := read(t, path)
	lines := strings.Split(src, "\n")
	if strings.Contains(src, "\n//line ") {
		return
	}
	if f.line < 1 || f.line > len(lines) {
		t.Errorf("%s:%d is outside the file", f.file, f.line)
		return
	}
	if f.source != lines[f.line-1] {
		t.Errorf("%s:%d: golden quotes %q, file holds %q", f.file, f.line, f.source, lines[f.line-1])
	}
	if f.col < 1 || f.col > len(lines[f.line-1])+1 {
		t.Errorf("%s:%d:%d: column outside the line", f.file, f.line, f.col)
	}
	if plainInt && f.blanks <= limit {
		t.Errorf("%s:%d: %d blank identifiers does not exceed the limit %d", f.file, f.line, f.blanks, limit)
	}
	if got, ok := topLevelBlanks(t, path, src, f.line, f.col); !ok {
		t.Errorf("%s:%d:%d: no assignment in a function body starts here", f.file, f.line, f.col)
	} else if got != f.blanks {
		t.Errorf("%s:%d:%d: golden says %d blank identifiers, the source holds %d", f.file, f.line, f.col, f.blanks, got)
	}
}

func topLevelBlanks(t *testing.T, path, src string, line, col int) (int, bool) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, strings.TrimSuffix(path, ".txt"), src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		for _, s := range fn.Body.List {
			as, ok := s.(*ast.AssignStmt)
			if !ok {
				continue
			}
			p := fset.PositionFor(as.Pos(), false)
			if p.Line != line || p.Column != col {
				continue
			}
			n := 0
			for _, l := range as.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == "_" {
					n++
				}
			}
			return n, true
		}
	}
	return 0, false
}

func TestSpecMentionsEveryCase(t *testing.T) {
	spec := read(t, "SPEC.md")
	for _, name := range caseDirs(t) {
		if !strings.Contains(spec, fmt.Sprintf("`%s`", name)) {
			t.Errorf("SPEC.md does not name the case %s", name)
		}
	}
}
