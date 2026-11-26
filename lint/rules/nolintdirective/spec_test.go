package nolintdirective_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const specRoot = "testdata/spec"

var (
	findingLine = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+): (.+) \(([a-z]+)\)$`)
	summaryLine = regexp.MustCompile(`^(\d+) issues?:$`)
	countLine   = regexp.MustCompile(`^\* ([a-z]+): (\d+)$`)
	editLine    = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+) \[(\d+),(\d+)\) "(.*)"$`)
	directive   = regexp.MustCompile("^directive `([^`]*)` (is unused for linter \"([^\"]+)\"|is unused|should be written without leading space as `([^`]*)`|should match `([^`]*)\\[:<comma-separated-linters>\\] \\[// <explanation>\\]`|should provide explanation such as `([^`]*) // this is why`|should mention specific linter such as `[^`]*:my-linter`)$")
	settingLine = func(key string) *regexp.Regexp { return regexp.MustCompile(`(?m)^\s+` + key + `:\s*(\S+)\s*$`) }
)

type truthy string

func (k truthy) on(cfg string) bool {
	m := settingLine(string(k)).FindStringSubmatch(cfg)
	if m == nil {
		return false
	}
	v := strings.Trim(m[1], `"`)
	if b, err := strconv.ParseBool(v); err == nil {
		return b
	}
	n, err := strconv.Atoi(v)
	return err == nil && n != 0
}

type finding struct {
	file      string
	line, col int
	message   string
	linter    string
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

func parseFindings(golden string, compile bool) (findings []finding, total int, counts map[string]int) {
	counts = map[string]int{}
	lines := strings.Split(strings.TrimSuffix(golden, "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		if m := findingLine.FindStringSubmatch(lines[i]); !compile && m != nil && i+1 < len(lines) {
			f := finding{file: m[1], message: m[4], linter: m[5], source: lines[i+1]}
			f.line, _ = strconv.Atoi(m[2])
			f.col, _ = strconv.Atoi(m[3])
			findings = append(findings, f)
			i += 2
			continue
		}
		if m := summaryLine.FindStringSubmatch(lines[i]); m != nil {
			total, _ = strconv.Atoi(m[1])
			continue
		}
		if m := countLine.FindStringSubmatch(lines[i]); m != nil {
			counts[m[1]], _ = strconv.Atoi(m[2])
		}
	}
	return findings, total, counts
}

func sourceFile(dir, name string) (string, bool) {
	p := filepath.Join(specRoot, dir, filepath.FromSlash(name))
	if exists(p) {
		return p, true
	}
	if exists(p + ".txt") {
		return p + ".txt", true
	}
	return p, false
}

func linterNames(d string) []string {
	text := strings.TrimSpace(strings.TrimLeft(d, "/"))
	text = strings.TrimSpace(strings.TrimPrefix(text, "nolint"))
	rest, ok := strings.CutPrefix(text, ":")
	if !ok {
		return nil
	}
	rest, _, _ = strings.Cut(rest, "//")
	var names []string
	for n := range strings.SplitSeq(rest, ",") {
		if n = strings.TrimSpace(n); n != "" {
			names = append(names, n)
		}
	}
	return names
}

func TestEveryCaseHasItsFiles(t *testing.T) {
	for _, name := range caseDirs(t) {
		t.Run(name, func(t *testing.T) {
			for _, f := range []string{"go.mod", ".golangci.yml", "stdout.golden", "exit.golden"} {
				if !exists(specRoot, name, f) {
					t.Errorf("missing %s", f)
				}
			}
			sources, _ := filepath.Glob(filepath.Join(specRoot, name, "*.go.txt"))
			if len(sources) == 0 {
				t.Error("no *.go.txt source")
			}
			exit := strings.TrimSpace(read(t, specRoot, name, "exit.golden"))
			if exit != "0" && exit != "1" && exit != "3" {
				t.Fatalf("exit.golden = %q, want 0, 1 or 3", exit)
			}
			if exit == "3" && !exists(specRoot, name, "stderr.golden") {
				t.Error("exit 3 without stderr.golden")
			}
			if exit != "1" && exists(specRoot, name, "edits.golden") {
				t.Errorf("edits.golden with exit %s", exit)
			}
			cfg := read(t, specRoot, name, ".golangci.yml")
			for _, want := range []string{"enable:\n    - nolintlint", "max-issues-per-linter: 0", "max-same-issues: 0", "uniq-by-line: false", "path: stdout"} {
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
			cfg := read(t, specRoot, name, ".golangci.yml")
			compile := strings.Contains(golden, "(typecheck)")
			findings, total, counts := parseFindings(golden, compile)
			switch exit {
			case "0":
				if golden != "0 issues.\n" {
					t.Errorf("exit 0 with stdout %q", golden)
				}
				return
			case "3":
				if golden != "" {
					t.Errorf("exit 3 with stdout %q", golden)
				}
				return
			}
			if total == 0 {
				t.Fatalf("exit 1 without a summary: %q", golden)
			}
			if compile {
				if counts["typecheck"] == 0 || len(findings) != 0 {
					t.Errorf("compile error case holds %d parsed findings and %d typecheck issues", len(findings), counts["typecheck"])
				}
				if m := regexp.MustCompile(`(?m)^(\S+\.go):(\d+):(\d+): (.*)$`).FindAllStringSubmatch(golden, -1); len(m) == 0 {
					t.Error("no compile error position")
				}
				for _, f := range findings {
					if f.linter == "nolintlint" || f.linter == "errcheck" {
						t.Errorf("%s finding next to a compile error: %s:%d", f.linter, f.file, f.line)
					}
				}
				return
			}
			if len(findings) != total {
				t.Errorf("summary says %d issues, golden holds %d", total, len(findings))
			}
			perLinter := map[string]int{}
			for _, f := range findings {
				perLinter[f.linter]++
			}
			for l, n := range perLinter {
				if counts[l] != n {
					t.Errorf("per-linter count for %s is %d, golden holds %d", l, counts[l], n)
				}
			}
			for i := 1; i < len(findings); i++ {
				a, b := findings[i-1], findings[i]
				if a.linter > b.linter ||
					a.linter == b.linter && (a.file > b.file ||
						a.file == b.file && (a.line > b.line || a.line == b.line && a.col > b.col)) {
					t.Errorf("findings out of order: %s %s:%d:%d before %s %s:%d:%d", a.linter, a.file, a.line, a.col, b.linter, b.file, b.line, b.col)
				}
			}
			for i := 1; i < len(findings); i++ {
				a, b := findings[i-1], findings[i]
				if a.linter == "nolintlint" && b.linter == "nolintlint" && a.file == b.file && a.line == b.line && a.col == b.col && messageRank(a.message) > messageRank(b.message) {
					t.Errorf("%s:%d:%d: %q comes before %q", a.file, a.line, a.col, a.message, b.message)
				}
			}
			for _, f := range findings {
				checkFinding(t, name, cfg, f)
			}
		})
	}
}

func checkFinding(t *testing.T, dir, cfg string, f finding) {
	t.Helper()
	path, ok := sourceFile(dir, f.file)
	if !ok {
		t.Errorf("%s: no such source", f.file)
		return
	}
	lines := strings.Split(read(t, path), "\n")
	if f.line < 1 || f.line > len(lines) {
		t.Errorf("%s:%d is outside the file", f.file, f.line)
		return
	}
	line := strings.TrimSuffix(lines[f.line-1], "\r")
	if f.source != line {
		t.Errorf("%s:%d: golden quotes %q, file holds %q", f.file, f.line, f.source, line)
	}
	if f.col < 1 || f.col > len(line)+1 {
		t.Errorf("%s:%d:%d: column outside the line", f.file, f.line, f.col)
		return
	}
	if f.linter != "nolintlint" {
		return
	}
	m := directive.FindStringSubmatch(f.message)
	if m == nil {
		t.Errorf("%s:%d:%d: message %q has none of the known shapes", f.file, f.line, f.col, f.message)
		return
	}
	d := m[1]
	if !strings.HasPrefix(line[f.col-1:], d) {
		t.Errorf("%s:%d:%d: the directive %q does not start at the column", f.file, f.line, f.col, d)
	}
	names := linterNames(d)
	switch {
	case m[3] != "":
		if !containsFold(names, m[3]) {
			t.Errorf("%s:%d:%d: %q is not named by %q", f.file, f.line, f.col, m[3], d)
		}
		if truthy("allow-unused").on(cfg) {
			t.Errorf("%s:%d: unused finding with allow-unused on", f.file, f.line)
		}
	case strings.HasPrefix(m[2], "is unused"):
		if len(names) != 0 && !containsFold(names, "all") {
			t.Errorf("%s:%d:%d: %q names linters but the message does not", f.file, f.line, f.col, d)
		}
		if truthy("allow-unused").on(cfg) {
			t.Errorf("%s:%d: unused finding with allow-unused on", f.file, f.line)
		}
	case m[4] != "":
		if want := "//" + strings.TrimLeft(strings.TrimPrefix(d, "//"), " \t"); m[4] != want {
			t.Errorf("%s:%d:%d: fixed form %q, want %q", f.file, f.line, f.col, m[4], want)
		}
	case m[5] != "":
		if got := expectedForm(d); m[5] != got {
			t.Errorf("%s:%d:%d: expected form %q, want %q", f.file, f.line, f.col, m[5], got)
		}
	case m[6] != "":
		if got := withoutExplanation(d); m[6] != got {
			t.Errorf("%s:%d:%d: example %q, want %q", f.file, f.line, f.col, m[6], got)
		}
		if !truthy("require-explanation").on(cfg) {
			t.Errorf("%s:%d: explanation finding without require-explanation", f.file, f.line)
		}
	default:
		if !truthy("require-specific").on(cfg) {
			t.Errorf("%s:%d: specific-linter finding without require-specific", f.file, f.line)
		}
		if len(names) != 0 && !containsFold(names, "all") {
			t.Errorf("%s:%d:%d: %q already names a linter", f.file, f.line, f.col, d)
		}
	}
}

func expectedForm(d string) string {
	base := withoutExplanation(d)
	if i := strings.Index(base, ":"); i >= 0 {
		return strings.TrimSpace(base[:i])
	}
	return base
}

func withoutExplanation(d string) string {
	if i := strings.Index(d[2:], "//"); i >= 0 {
		d = d[:2+i]
	}
	return strings.TrimSpace(d)
}

func messageRank(message string) int {
	switch {
	case strings.Contains(message, "should be written without leading space"):
		return 0
	case strings.Contains(message, "should mention specific linter"):
		return 1
	case strings.Contains(message, "is unused"):
		return 2
	case strings.Contains(message, "should provide explanation"):
		return 3
	}
	return 0
}

func containsFold(list []string, want string) bool {
	for _, s := range list {
		if strings.EqualFold(s, want) {
			return true
		}
	}
	return false
}

func TestEditsAgreeWithFindings(t *testing.T) {
	for _, name := range caseDirs(t) {
		t.Run(name, func(t *testing.T) {
			if strings.TrimSpace(read(t, specRoot, name, "exit.golden")) != "1" {
				return
			}
			golden := read(t, specRoot, name, "stdout.golden")
			if strings.Contains(golden, "(typecheck)") {
				return
			}
			findings, _, _ := parseFindings(golden, false)
			type key struct {
				file      string
				line, col int
			}
			edits := map[key][]string{}
			if exists(specRoot, name, "edits.golden") {
				for _, l := range strings.Split(strings.TrimSuffix(read(t, specRoot, name, "edits.golden"), "\n"), "\n") {
					m := editLine.FindStringSubmatch(l)
					if m == nil {
						t.Fatalf("edit line %q does not parse", l)
					}
					ln, _ := strconv.Atoi(m[2])
					col, _ := strconv.Atoi(m[3])
					from, _ := strconv.Atoi(m[4])
					to, _ := strconv.Atoi(m[5])
					path, _ := sourceFile(name, m[1])
					src := read(t, path)
					if to > len(src) || from >= to {
						t.Fatalf("edit %q is outside the file", l)
					}
					k := key{m[1], ln, col}
					edits[k] = append(edits[k], m[6])
					old := src[from:to]
					if got := strings.Count(src[:from], "\n") + 1; got != ln {
						t.Errorf("edit %q starts on line %d", l, got)
					}
					if got := from - strings.LastIndex(src[:from], "\n"); got != col {
						t.Errorf("edit %q starts at column %d", l, got)
					}
					switch m[6] {
					case "":
						if !strings.HasPrefix(old, "//") || strings.Contains(old, "\n") {
							t.Errorf("edit %q deletes %q, not a comment", l, old)
						}
					case "//":
						if strings.TrimLeft(old[2:], " \t") != "" || len(old) <= 2 || !strings.HasPrefix(old, "//") {
							t.Errorf("edit %q rewrites %q, not slashes and blanks", l, old)
						}
					default:
						t.Errorf("edit %q has an unknown replacement", l)
					}
				}
			}
			want := map[key][]string{}
			for _, f := range findings {
				if f.linter != "nolintlint" {
					continue
				}
				m := directive.FindStringSubmatch(f.message)
				if m == nil {
					continue
				}
				k := key{f.file, f.line, f.col}
				switch {
				case m[4] != "":
					want[k] = append(want[k], "//")
				case m[3] != "":
					if len(linterNames(m[1])) <= 1 {
						want[k] = append(want[k], "")
					}
				case m[2] == "is unused":
					want[k] = append(want[k], "")
				}
			}
			for k, w := range want {
				got := append([]string(nil), edits[k]...)
				sort.Strings(got)
				sort.Strings(w)
				if strings.Join(got, "|") != strings.Join(dedupe(w), "|") {
					t.Errorf("%s:%d:%d: edits %q, findings want %q", k.file, k.line, k.col, got, dedupe(w))
				}
			}
			for k := range edits {
				if _, ok := want[k]; !ok {
					t.Errorf("%s:%d:%d: an edit without a finding that offers one", k.file, k.line, k.col)
				}
			}
		})
	}
}

func dedupe(s []string) []string {
	var out []string
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

func TestSpecMentionsEveryCase(t *testing.T) {
	spec := read(t, "SPEC.md")
	for _, name := range caseDirs(t) {
		if !strings.Contains(spec, fmt.Sprintf("`%s`", name)) {
			t.Errorf("SPEC.md does not name the case %s", name)
		}
	}
}
