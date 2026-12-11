package app_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type claim struct {
	doc, text string
	check     func(t *testing.T)
}

func spaces(s string) string {
	return strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(s, " "))
}

func TestDocClaims(t *testing.T) {
	for _, c := range claims() {
		t.Run(c.text, func(t *testing.T) {
			if !strings.Contains(spaces(readGuide(t, c.doc)), spaces(c.text)) {
				t.Fatalf("%s no longer says %q: update the claim and its check together", c.doc, c.text)
			}
			c.check(t)
		})
	}
}

func readGuide(t *testing.T, dir string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", dir, "*.mdx"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no guide pages under %s: %v", dir, err)
	}
	var all strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, ".pt-br.mdx") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		all.Write(b)
	}
	return all.String()
}

func selects(t *testing.T, dir string, change map[string]string, extra []string, want ...string) {
	t.Helper()
	write(t, dir, change)
	code, out, errOut := run(t, dir, append([]string{"-dry-run", "-since", "HEAD"}, extra...)...)
	if code != 0 || !slices.Equal(lines(out), want) {
		t.Fatalf("code %d out %q err %q, want %v", code, out, errOut, want)
	}
}

func recordRun(t *testing.T, dir string) {
	t.Helper()
	if code, out, errOut := run(t, dir, "-all"); code != 0 {
		t.Fatalf("recording run: code %d out %q err %q", code, out, errOut)
	}
}

func claims() []claim {
	const doc = "docs/site/content/docs/guide/test-runner"
	return []claim{
		{doc, "| A `.go` file of a package, also one excluded by build constraints or deleted | That package and its dependents |", func(t *testing.T) {
			t.Helper()
			selects(t, repo(t), map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"}, nil, "example.com/m/a", "example.com/m/b")
			dir := repo(t)
			if err := os.Remove(filepath.Join(dir, "a", "a.go")); err != nil {
				t.Fatal(err)
			}
			selects(t, dir, map[string]string{"a/doc.go": "package a\n"}, nil, "example.com/m/a", "example.com/m/b")
		}},
		{doc, "| A `_test.go` file | That package only |", func(t *testing.T) {
			t.Helper()
			selects(t, repo(t), map[string]string{"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { t.Log(1) }\n"}, nil, "example.com/m/a")
		}},
		{doc, "| An embedded file, a file under `testdata/` or `_dir/`, any other file in a package directory | The owning package and its dependents |", func(t *testing.T) {
			t.Helper()
			selects(t, repo(t), map[string]string{"a/testdata/x.txt": "x\n"}, []string{"-no-cache"}, "example.com/m/a", "example.com/m/b", "example.com/m/c")
			dir := repo(t)
			recordRun(t, dir)
			selects(t, dir, map[string]string{"a/data.bin": "x\n"}, nil, "example.com/m/a", "example.com/m/b")
		}},
		{doc, "| Any other `go.mod`, `go.sum`, `go.work`, `go.work.sum` change, `vendor/` | Every package |", func(t *testing.T) {
			t.Helper()
			selects(t, repo(t), map[string]string{"go.sum": "example.com/x v1.0.0 h1:abc=\n"}, nil, "./...")
		}},
		{doc, "| Any file that is not a `.go` file, wherever it is | Also every package with tests and no complete record of what its last run read", func(t *testing.T) {
			t.Helper()
			selects(t, repo(t), map[string]string{"docs/readme.md": "more\n"}, nil, "example.com/m/a", "example.com/m/b", "example.com/m/c")
		}},
		{doc, "| Any other file outside every package: CI, config, docs, scripts | Only the tests above by default; `--outside all` runs every package |", func(t *testing.T) {
			t.Helper()
			dir := repo(t)
			recordRun(t, dir)
			selects(t, dir, map[string]string{"docs/readme.md": "more\n"}, nil)
			code, out, errOut := run(t, dir, "-dry-run", "-since", "HEAD", "-outside", "all")
			if code != 0 || !slices.Equal(lines(out), []string{"./..."}) {
				t.Fatalf("--outside all: code %d out %q err %q", code, out, errOut)
			}
		}},
		{doc, "| No git, an unknown `--since`, no merge base (a shallow clone), a module that fails to load | Every package, with a warning |", func(t *testing.T) {
			t.Helper()
			dir := repo(t)
			code, out, errOut := run(t, dir, "-dry-run", "-since", "nope")
			if code != 0 || !slices.Equal(lines(out), []string{"./..."}) || !strings.Contains(errOut, "warning") {
				t.Fatalf("unknown --since: code %d out %q err %q", code, out, errOut)
			}
		}},
		{doc, "vxtest lists the files changed since the merge base of `--base` (default `origin/main`) and `HEAD`, or since `--since <rev>`, including staged, unstaged and untracked files.", func(t *testing.T) {
			t.Helper()
			dir := repo(t)
			git(t, dir, "branch", "base")
			write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"})
			git(t, dir, "add", "a/a.go")
			git(t, dir, "commit", "-qm", "change a")
			write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
			write(t, dir, map[string]string{"b/extra.go": "package b\n"})
			want := []string{"example.com/m/a", "example.com/m/b", "example.com/m/c"}
			for _, args := range [][]string{{"-base", "base"}, {"-since", "HEAD~1"}} {
				code, out, errOut := run(t, dir, append([]string{"-dry-run"}, args...)...)
				if code != 0 || !slices.Equal(lines(out), want) {
					t.Fatalf("%v: code %d out %q err %q", args, code, out, errOut)
				}
			}
			git(t, dir, "add", "c/c.go")
			code, out, _ := run(t, dir, "-dry-run", "-since", "HEAD")
			if code != 0 || !slices.Equal(lines(out), []string{"example.com/m/b", "example.com/m/c"}) {
				t.Fatalf("staged and untracked: code %d out %q", code, out)
			}
		}},
		{doc, "The selection summary and the phase line go to standard error, so standard output is exactly what `go test` prints.", func(t *testing.T) {
			t.Helper()
			dir := repo(t)
			write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
			code, out, errOut := run(t, dir, "-since", "HEAD", "-dry-run", "-explain")
			if code != 0 || strings.Contains(out, "selected") || !strings.Contains(errOut, "packages selected") {
				t.Fatalf("code %d out %q err %q", code, out, errOut)
			}
		}},
		{doc, "| 0 | Nothing selected, or `go test` passed |", func(t *testing.T) {
			t.Helper()
			dir := repo(t)
			write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 2 }\n"})
			if code, out, errOut := run(t, dir, "-since", "HEAD", "--", "-count=1"); code != 1 || !strings.Contains(out, "FAIL") {
				t.Fatalf("a failing test: code %d out %q err %q", code, out, errOut)
			}
			dir = repo(t)
			write(t, dir, map[string]string{"docs/readme.md": "more\n"})
			if code, out, _ := run(t, dir, "-since", "HEAD", "-ignore", "docs/**"); code != 0 || out != "" {
				t.Fatalf("nothing selected: code %d out %q", code, out)
			}
			if code, _, _ := run(t, dir, "-format", "xml"); code != 2 {
				t.Fatalf("bad flag: code %d", code)
			}
		}},
		{doc, "vxtest --dry-run --format json", func(t *testing.T) {
			t.Helper()
			dir := repo(t)
			write(t, dir, map[string]string{"c/c.go": "package c\n\nconst X = 1\n"})
			code, out, _ := run(t, dir, "-since", "HEAD", "-dry-run", "-format", "json")
			if code != 0 || !strings.Contains(out, `"example.com/m/c"`) || !strings.HasPrefix(strings.TrimSpace(out), "{") {
				t.Fatalf("code %d out %q", code, out)
			}
		}},
	}
}
