package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "vxlint-app-cache")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("XDG_CACHE_HOME", dir); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

var cachedCount = regexp.MustCompile(`cached=(\d+)`)

func cachedRun(t *testing.T, dir string, args ...string) int {
	t.Helper()
	args = append(args, dir)
	out, errOut, _ := lint(args...)
	plain, plainErr, _ := lint(append([]string{"-no-cache"}, args...)...)
	if out != plain {
		t.Fatalf("cached output differs from -no-cache:\n%s\nwant:\n%s", out, plain)
	}
	if !strings.Contains(plainErr, "cached=0") {
		t.Fatalf("-no-cache reports a hit: %s", plainErr)
	}
	m := cachedCount.FindStringSubmatch(errOut)
	if m == nil {
		t.Fatalf("no cached count in %q", errOut)
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func TestConfigChangesReLintOnlyTheFilesTheyTouch(t *testing.T) {
	dir := fixture(t, map[string]string{"a/x.go": missing, "a/y.go": "package m\n\nfunc init() {}\n", "b/z.go": missing, ".vxlint.yml": "rules: {}\n"})
	setConfig := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, ".vxlint.yml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	steps := []struct {
		name, config string
		want         int
	}{
		{"first run", "rules: {}\n", 0},
		{"no change", "rules: {}\n", 3},
		{"an override level for a/**", "overrides:\n  - files: ['a/**']\n    rules: {doc-comment: warn}\n", 1},
		{"same config", "overrides:\n  - files: ['a/**']\n    rules: {doc-comment: warn}\n", 3},
		{"an override option for b/**", "overrides:\n  - files: ['a/**']\n    rules: {doc-comment: warn}\n  - files: ['b/**']\n    options: {layout: {forbidden-folders: [b]}}\n", 2},
		{"a top-level option that an override replaces for b/**", "options: {layout: {forbidden-folders: [a]}}\noverrides:\n  - files: ['a/**']\n    rules: {doc-comment: warn}\n  - files: ['b/**']\n    options: {layout: {forbidden-folders: [b]}}\n", 1},
		{"a top-level option", "options: {forbid-call: {exclude-dirs: [x]}, layout: {forbidden-folders: [a]}}\noverrides:\n  - files: ['a/**']\n    rules: {doc-comment: warn}\n  - files: ['b/**']\n    options: {layout: {forbidden-folders: [b]}}\n", 0},
		{"a level of a rule for every file", "rules: {no-init: warn}\n", 0},
		{"back to a config seen before: the index keeps only the last result of a file", "rules: {}\n", 0},
		{"cache: false", "cache: false\n", 0},
	}
	for _, s := range steps {
		setConfig(s.config)
		if got := cachedRun(t, dir); got != s.want {
			t.Fatalf("%s: cached=%d, want %d", s.name, got, s.want)
		}
	}
	if got := cachedRun(t, dir, "-rules", "doc-comment"); got != 0 {
		t.Fatalf("-rules: cached=%d, want 0", got)
	}
	if got := cachedRun(t, dir, "-full-parse"); got != 0 {
		t.Fatalf("-full-parse: cached=%d, want 0", got)
	}
}

func TestCacheCommand(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules: {}\n"})
	cachedRun(t, dir)
	out, _, err := lint("cache", "stats")
	if err != nil || !regexp.MustCompile(`lint: entries=0 indexes=[1-9]`).MatchString(out) || !strings.Contains(out, "typed: entries=0 bytes=0") {
		t.Fatalf("stats = %q, %v", out, err)
	}
	out, _, err = lint("cache", "stats", "-format", "json")
	var u struct {
		Dir  string `json:"dir"`
		Lint struct {
			Entries, Indexes int
			Bytes            int64
		} `json:"lint"`
		Typed struct{ Entries int } `json:"typed"`
	}
	if err != nil || json.Unmarshal([]byte(out), &u) != nil || u.Dir == "" || u.Lint.Entries != 0 || u.Lint.Indexes == 0 || u.Lint.Bytes == 0 {
		t.Fatalf("stats -format json = %q, %v", out, err)
	}
	other := t.TempDir()
	if out, _, err := lint("cache", "stats", "-cache-dir", other, "-format", "json"); err != nil || !strings.Contains(out, `"entries": 0`) || !strings.Contains(out, other) {
		t.Fatalf("stats -cache-dir = %q, %v", out, err)
	}
	if _, _, err := lint("cache", "clean"); err != nil {
		t.Fatal(err)
	}
	out, _, err = lint("cache", "stats")
	if err != nil || !strings.Contains(out, "lint: entries=0 indexes=0 bytes=0") {
		t.Fatalf("stats after clean = %q, %v", out, err)
	}
	for _, args := range [][]string{{"cache"}, {"cache", "nope"}, {"cache", "stats", "-format", "xml"}, {"cache", "stats", "extra"}} {
		if _, _, err := lint(args...); err == nil || !strings.Contains(err.Error(), "usage: vxlint cache clean") {
			t.Errorf("%q: %v", args, err)
		}
	}
}

func TestCacheDirAndNoCacheGovernBothTiers(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules: {}\n"})
	root := t.TempDir()
	if _, errOut, _ := lint("-cache-dir", root, dir); !strings.Contains(errOut, "cached=0") {
		t.Fatalf("first run: %s", errOut)
	}
	if _, errOut, _ := lint("-cache-dir", root, dir); !strings.Contains(errOut, "cached=1") {
		t.Fatalf("second run: %s", errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "lint")); err != nil {
		t.Fatalf("no lint/ under -cache-dir: %v", err)
	}
	if _, errOut, _ := lint("-cache-dir", root, "-no-cache", dir); !strings.Contains(errOut, "cached=0") {
		t.Fatalf("-no-cache: %s", errOut)
	}
}

func TestCleanResultsKeepsTheDependencyTier(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": "package m\n\nimport \"context\"\n\nfunc Leak() { _, _ = context.WithCancel(context.TODO()) }\n"})
	root := t.TempDir()
	stats := regexp.MustCompile(`typed: packages=\d+ roots=\d+ checked=(\d+) cached=(\d+)`)
	run := func() (checked, cached string) {
		t.Helper()
		_, errOut, _ := lint("-cache-dir", root, "-rules", "none", "-typed", "lostcancel", dir)
		m := stats.FindStringSubmatch(errOut)
		if m == nil {
			t.Fatalf("no typed stats in %q", errOut)
		}
		return m[1], m[2]
	}
	clean := func(args ...string) {
		t.Helper()
		if _, _, err := lint(append([]string{"cache", "clean", "-cache-dir", root}, args...)...); err != nil {
			t.Fatal(err)
		}
	}
	run()
	clean("-results")
	if checked, cached := run(); checked == "0" || cached == "0" {
		t.Fatalf("after clean -results: checked=%s cached=%s; the project is checked again and the standard library comes from the deps tier", checked, cached)
	}
	clean()
	if _, cached := run(); cached != "0" {
		t.Fatalf("after clean: cached=%s, want 0", cached)
	}
}

func TestOptionsWithPointersKeepTheCacheWarm(t *testing.T) {
	cfg := "options: {forbid-call: {tests: false}}\noverrides:\n  - files: ['**/*_test.go']\n    options: {forbid-call: {tests: true}}\n"
	dir := fixture(t, map[string]string{"a.go": missing, "a_test.go": missing, "b_test.go": missing, ".vxlint.yml": cfg})
	if got := cachedRun(t, dir); got != 0 {
		t.Fatalf("first run: cached=%d, want 0", got)
	}
	if got := cachedRun(t, dir); got != 3 {
		t.Fatalf("second run: cached=%d, want 3: a file whose options hold a pointer was linted again", got)
	}
}
