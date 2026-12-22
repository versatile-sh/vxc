package app_test

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func initTree(t *testing.T, exclusions string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.24\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n  exclusions:\n" + exclusions,
		"a/a.go":        "package a\n\nfunc init() {}\n",
		"b/b.go":        "package b\n\nfunc init() {}\n",
		"sub/c/c.go":    "package c\n\nfunc init() {}\n",
	})
	return dir
}

func reportedFiles(t *testing.T, dir, out string) []string {
	t.Helper()
	var got []struct {
		File string `json:"file"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json output: %v\n%s", err, out)
	}
	var files []string
	for _, f := range got {
		rel, err := filepath.Rel(dir, f.File)
		if err != nil || strings.HasPrefix(rel, "..") {
			rel = f.File
		}
		files = append(files, filepath.ToSlash(rel))
	}
	slices.Sort(files)
	return files
}

// TestLinterExclusionsPathsExceptMatchesGolangciLint checks linters.exclusions.paths-except against golangci-lint 2.15.0:
// it keeps only the findings in a file one of its expressions matches.
func TestLinterExclusionsPathsExceptMatchesGolangciLint(t *testing.T) {
	cases := []struct {
		name, exclusions string
		want             []string
	}{
		{"one expression", "    paths-except: [\"^a/\"]\n", []string{"a/a.go"}},
		{"any expression keeps", "    paths-except: [\"^a/\", \"^sub/\"]\n", []string{"a/a.go", "sub/c/c.go"}},
		{"with paths", "    paths: [\"^b/\"]\n    paths-except: [\"^a/\"]\n", []string{"a/a.go"}},
		{"empty", "    paths-except: []\n", []string{"a/a.go", "b/b.go", "sub/c/c.go"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := initTree(t, c.exclusions)
			out, errOut, err := lintIn(dir, "-no-cache", "-delegate=false", "-typed-engine", "off", "-format", "json")
			if failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			if got := reportedFiles(t, dir, out); !slices.Equal(got, c.want) {
				t.Fatalf("findings in %v, want %v (golangci-lint 2.15.0)", got, c.want)
			}
		})
	}
}

// TestWarnUnusedMatchesGolangciLint checks linters.exclusions.warn-unused against golangci-lint 2.15.0: the same warning
// lines, as a set, for every path pattern and rule that matched no finding, and none without warn-unused.
func TestWarnUnusedMatchesGolangciLint(t *testing.T) {
	cases := []struct {
		name, exclusions string
		want             []string
	}{
		{"unused", "    warn-unused: true\n    paths: [\"^nomatch/\"]\n    paths-except: [\"^a/\", \"^zz/\"]\n    rules:\n      - linters: [gochecknoinits]\n        text: nomatch\n      - linters: [gochecknoinits]\n        path: \"^b/\"\n", []string{
			`level=warning msg="[runner/exclusion_paths] The pattern \"^nomatch/\" match no issues"`,
			`level=warning msg="[runner/exclusion_paths] The pattern \"^zz/\" match no issues"`,
			`level=warning msg="[runner/exclusion_rules] Skipped 0 issues by rules: [Text: \"nomatch\", Linters: \"gochecknoinits\"]"`,
			`level=warning msg="[runner/exclusion_rules] Skipped 0 issues by rules: [Path: \"^b/\", Linters: \"gochecknoinits\"]"`,
		}},
		{"every one used", "    warn-unused: true\n    paths: [\"^sub/\", \"^b/\"]\n    rules:\n      - linters: [gochecknoinits]\n        path: \"^a/\"\n", nil},
		{"off", "    warn-unused: false\n    paths: [\"^nomatch/\"]\n    rules:\n      - linters: [gochecknoinits]\n        text: nomatch\n", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := initTree(t, c.exclusions)
			cache := t.TempDir()
			for run := range 2 {
				_, errOut, err := lintIn(dir, "-cache-dir", cache, "-delegate=false", "-typed-engine", "off")
				if failed(err) {
					t.Fatalf("%v: %s", err, errOut)
				}
				var got []string
				for l := range strings.Lines(errOut) {
					if strings.HasPrefix(l, "level=warning") {
						got = append(got, strings.TrimSuffix(l, "\n"))
					}
				}
				slices.Sort(got)
				want := slices.Sorted(slices.Values(c.want))
				if !slices.Equal(got, want) {
					t.Fatalf("run %d warnings:\n%s\nwant (golangci-lint 2.15.0):\n%s", run+1, strings.Join(got, "\n"), strings.Join(want, "\n"))
				}
			}
			var u struct{ Lint struct{ Indexes int } }
			if out, _, err := lint("cache", "stats", "-cache-dir", cache, "-format", "json"); err != nil || json.Unmarshal([]byte(out), &u) != nil || u.Lint.Indexes < 2 {
				t.Fatalf("the syntax results are not cached: %v: %s", err, out)
			}
		})
	}
}

// TestWarnUnusedKeepsTheTypedCache checks that warn-unused does not turn the typed cache off: the first run fills it, the second
// replays it without adding an entry, and both warn about the same exclusions, a used rule included.
func TestWarnUnusedKeepsTheTypedCache(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [ineffassign]\n  exclusions:\n    warn-unused: true\n    rules:\n" +
			"      - linters: [ineffassign]\n        path: \"^a/\"\n      - linters: [ineffassign]\n        text: nomatch\n",
		"a/a.go": "package a\n\nfunc F() int {\n\tx := 1\n\tx = 2\n\treturn 3\n}\n",
		"b/b.go": "package b\n\nfunc G() int {\n\ty := 1\n\ty = 2\n\treturn 3\n}\n",
	})
	exe := nolintTypedExe(t)
	cache := t.TempDir()
	typedEntries := func() int {
		t.Helper()
		out, _, err := lint("cache", "stats", "-cache-dir", cache, "-format", "json")
		var u struct {
			Typed struct{ Entries int } `json:"typed"`
		}
		if err != nil || json.Unmarshal([]byte(out), &u) != nil {
			t.Fatalf("cache stats: %v: %s", err, out)
		}
		return u.Typed.Entries
	}
	var first []string
	filled := 0
	for run := range 2 {
		out, errOut, err := lintIn(dir, "-cache-dir", cache, "-delegate=false", "-typed-executable", exe)
		if failed(err) {
			t.Fatalf("run %d: %v: %s", run+1, err, errOut)
		}
		if !strings.Contains(out, "b/b.go") || strings.Contains(out, "a/a.go") {
			t.Fatalf("run %d findings:\n%s", run+1, out)
		}
		var got []string
		for l := range strings.Lines(errOut) {
			if strings.HasPrefix(l, "level=warning") {
				got = append(got, l)
			}
		}
		slices.Sort(got)
		n := typedEntries()
		if run == 0 {
			if n == 0 {
				t.Fatal("cold run wrote no typed cache entry")
			}
			if len(got) != 1 || !strings.Contains(got[0], `Text: \"nomatch\"`) {
				t.Fatalf("cold warnings:\n%s", strings.Join(got, ""))
			}
			first, filled = got, n
		} else {
			if n != filled {
				t.Fatalf("hot run changed the typed cache from %d to %d entries: it did not replay it", filled, n)
			}
			if !slices.Equal(got, first) {
				t.Fatalf("hot warnings:\n%s\nwant (cold):\n%s", strings.Join(got, ""), strings.Join(first, ""))
			}
		}
	}
}
