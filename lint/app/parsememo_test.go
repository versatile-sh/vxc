package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func memoModule(t *testing.T) (dir, cacheDir string) {
	t.Helper()
	dir = t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":      "module fx\n\ngo 1.22\n",
		"a/a.go":      "package a\n\n// A is one.\nfunc A() int { return 1 }\n",
		"a/b.go":      "package a\n\n// B is two.\nfunc B() int { return 2 }\n",
		"r/r.go":      "package r\n\nimport \"fx/a\"\n\nvar _ = a.A\n",
		"r/r_test.go": "package r\n\nfunc helper() int { return 3 }\n",
	})
	return dir, t.TempDir()
}

func memoRun(t *testing.T, dir, cacheDir string) (parses int64, code int, out string) {
	t.Helper()
	t.Chdir(dir)
	var o, e strings.Builder
	before := app.FileParses()
	code = app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-cache-dir", cacheDir, "-typed", "govet", "./..."}, &o, &e)
	return app.FileParses() - before, code, o.String() + e.String()
}

func TestANoEditRunParsesNoFileAndAnEditParsesOnlyThatFile(t *testing.T) {
	dir, cacheDir := memoModule(t)
	if n, code, out := memoRun(t, dir, cacheDir); n == 0 || code != 0 {
		t.Fatalf("cold run: %d parses, exit %d, want some parses and exit 0\n%s", n, code, out)
	}
	if n, code, out := memoRun(t, dir, cacheDir); n != 0 || code != 0 {
		t.Fatalf("no-edit rerun: %d parses, exit %d, want 0 and exit 0\n%s", n, code, out)
	}
	vxlinttest.Write(t, dir, map[string]string{"a/b.go": "package a\n\n// B is two.\nfunc B() int { return 9 }\n"})
	if n, code, out := memoRun(t, dir, cacheDir); n != 1 || code != 0 {
		t.Fatalf("one edited file: %d parses, exit %d, want 1 and exit 0\n%s", n, code, out)
	}
}

func TestASyntaxErrorIntroducedAfterACachedRunIsReplayedFromTheMemo(t *testing.T) {
	dir, cacheDir := memoModule(t)
	for range 2 {
		if _, code, out := memoRun(t, dir, cacheDir); code != 0 {
			t.Fatalf("clean run: exit %d\n%s", code, out)
		}
	}
	vxlinttest.Write(t, dir, map[string]string{"a/b.go": "package a\n\n// B is two.\nfunc B() int { return ) }\n\n// C is three.\nfunc C() int { return ] }\n"})
	memoOnly := []string{"a/b.go:4:23: expected operand, found ')'", "a/b.go:7:16: expected ';', found 'return'"}
	n, code, first := memoRun(t, dir, cacheDir)
	if n != 1 || code != 1 {
		t.Fatalf("broken file: %d parses, exit %d, want 1 and exit 1\n%s", n, code, first)
	}
	for _, want := range memoOnly {
		if !strings.Contains(first, want) {
			t.Fatalf("broken file: missing %q\n%s", want, first)
		}
	}
	findings := func(out string) string {
		var lines []string
		for l := range strings.Lines(out) {
			if strings.HasPrefix(l, "a/") {
				lines = append(lines, l)
			}
		}
		return strings.Join(lines, "")
	}
	n, code, again := memoRun(t, dir, cacheDir)
	if n != 0 || code != 1 || findings(again) != findings(first) {
		t.Fatalf("rerun: %d parses, exit %d, want 0, exit 1 and the same output\n%s\nwant\n%s", n, code, again, first)
	}
	vxlinttest.Write(t, dir, map[string]string{"a/b.go": "package a\n\n// B is two.\nfunc B() int { return 2 }\n"})
	if _, code, out := memoRun(t, dir, cacheDir); code != 0 || strings.Contains(out, "a/b.go") {
		t.Fatalf("fixed file still reported: exit %d\n%s", code, out)
	}
}

func TestABodylessFuncIntroducedAfterACachedRunIsReportedAgainFromTheMemo(t *testing.T) {
	dir, cacheDir := memoModule(t)
	for range 2 {
		if _, code, out := memoRun(t, dir, cacheDir); code != 0 {
			t.Fatalf("clean run: exit %d\n%s", code, out)
		}
	}
	src := filepath.Join(dir, "a", "b.go")
	if err := os.WriteFile(src, []byte("package a\n\n// B is two.\nfunc B() int\n\nvar _ = 0000000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, wantParses := range []int64{1, 0} {
		n, code, out := memoRun(t, dir, cacheDir)
		if n != wantParses || code != 1 || !strings.Contains(out, "a/b.go:4:6: missing function body") {
			t.Fatalf("run %d: %d parses, exit %d, want %d, exit 1 and the missing body of a/b.go\n%s", i, n, code, wantParses, out)
		}
	}
}

func TestATrustedStatReadsNoFileAndASameSizeEditThatKeepsTheModTimeIsRead(t *testing.T) {
	app.SetMemoClock(t, func() time.Time { return time.Now().Add(time.Hour) })
	dir, cacheDir := memoModule(t)
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	b := filepath.Join(dir, "a", "b.go")
	for _, f := range []string{"a/a.go", "a/b.go", "r/r.go", "r/r_test.go"} {
		if err := os.Chtimes(filepath.Join(dir, f), old, old); err != nil {
			t.Fatal(err)
		}
	}
	run := func() (reads, parses int64, code int, out string) {
		t.Helper()
		before := app.FileReads()
		parses, code, out = memoRun(t, dir, cacheDir)
		return app.FileReads() - before, parses, code, out
	}
	if reads, parses, code, out := run(); reads == 0 || parses == 0 || code != 0 {
		t.Fatalf("cold run: %d reads, %d parses, exit %d, want some reads and parses and exit 0\n%s", reads, parses, code, out)
	}
	if reads, parses, code, out := run(); reads != 0 || parses != 0 || code != 0 {
		t.Fatalf("no-edit rerun: %d reads, %d parses, exit %d, want 0, 0 and exit 0\n%s", reads, parses, code, out)
	}
	clean, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(clean), "return 2 }", "return 2 )", 1)
	if len(broken) != len(clean) || broken == string(clean) {
		t.Fatal("the edit must keep the size")
	}
	if err := os.WriteFile(b, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(b, old, old); err != nil {
		t.Fatal(err)
	}
	reads, parses, code, out := run()
	if reads != 1 || parses != 1 || code != 1 || !strings.Contains(out, "a/b.go:4:") {
		t.Fatalf("same-size edit with the mod time kept: %d reads, %d parses, exit %d, want 1, 1, exit 1 and the syntax error of a/b.go\n%s", reads, parses, code, out)
	}
}

func TestANoEditRunParsesNoFileWhenTheConfigWarnsOfUnusedExclusions(t *testing.T) {
	dir, cacheDir := memoModule(t)
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable:\n    - govet\n  exclusions:\n    warn-unused: true\n    rules:\n      - path: _test\\.go\n        linters:\n          - govet\n"})
	run := func() (int64, int, string) {
		t.Helper()
		t.Chdir(dir)
		var o, e strings.Builder
		before := app.FileParses()
		code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-cache-dir", cacheDir, "./..."}, &o, &e)
		return app.FileParses() - before, code, o.String() + e.String()
	}
	if n, code, out := run(); n == 0 || code != 0 || !strings.Contains(out, "Skipped 0 issues by rules") {
		t.Fatalf("cold run: %d parses, exit %d, want some parses, exit 0 and the unused exclusion warning\n%s", n, code, out)
	}
	if n, code, out := run(); n != 0 || code != 0 || !strings.Contains(out, "Skipped 0 issues by rules") {
		t.Fatalf("no-edit rerun: %d parses, exit %d, want 0, exit 0 and the unused exclusion warning\n%s", n, code, out)
	}
	vxlinttest.Write(t, dir, map[string]string{"a/b.go": "package a\n\n// B is two.\nfunc B() int { return 2 \n"})
	if n, code, out := run(); n != 1 || code != 1 || !strings.Contains(out, "a/b.go:4:") {
		t.Fatalf("syntax error: %d parses, exit %d, want 1, exit 1 and the syntax error of a/b.go\n%s", n, code, out)
	}
}
