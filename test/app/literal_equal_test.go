package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	refOpen  = regexp.MustCompile(`\b(?:os\.(?:Open|OpenFile|ReadFile|ReadDir|Stat|Lstat|DirFS)|ioutil\.(?:ReadFile|ReadDir))\(\s*("(?:[^"\\]|\\.)*"|` + "`[^`]*`" + `)`)
	refPaths = regexp.MustCompile(`\bPaths:\s*\[\]string\{([^}]*)\}`)
	refJoin  = regexp.MustCompile(`\bfilepath\.Join\(((?:\s*"(?:[^"\\]|\\.)*"\s*,?)+)\)`)
)

func literalPathsRegexp(src string) []string {
	var out []string
	for _, m := range refOpen.FindAllStringSubmatch(src, -1) {
		if s, err := strconv.Unquote(m[1]); err == nil && s != "" && !filepath.IsAbs(s) {
			out = append(out, s)
		}
	}
	for _, m := range refPaths.FindAllStringSubmatch(src, -1) {
		for _, q := range quoted().FindAllString(m[1], -1) {
			if p, err := strconv.Unquote(q); err == nil && p != "" && !filepath.IsAbs(p) {
				out = append(out, p)
			}
		}
	}
	for _, m := range refJoin.FindAllStringSubmatch(src, -1) {
		var parts []string
		for _, q := range quoted().FindAllString(m[1], -1) {
			if s, err := strconv.Unquote(q); err == nil {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 && !filepath.IsAbs(parts[0]) {
			out = append(out, filepath.Join(parts...))
		}
	}
	return out
}

func literalSources(tb testing.TB) []string {
	tb.Helper()
	var cases []string
	roots := []string{"../.."}
	if v := os.Getenv("VXTEST_LITERAL_CORPUS"); v != "" {
		roots = append(roots, strings.Fields(v)...)
	}
	for _, r := range roots {
		_ = filepath.WalkDir(r, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, "_test.go") {
				if b, err := os.ReadFile(p); err == nil {
					cases = append(cases, string(b))
				}
			}
			return nil
		})
	}
	return cases
}

func BenchmarkLiteralPaths(b *testing.B) {
	srcs := literalSources(b)
	b.ResetTimer()
	for range b.N {
		for _, s := range srcs {
			_ = literalPaths(s)
		}
	}
}

func BenchmarkLiteralPathsRegexp(b *testing.B) {
	srcs := literalSources(b)
	b.ResetTimer()
	for range b.N {
		for _, s := range srcs {
			_ = literalPathsRegexp(s)
		}
	}
}

func TestLiteralPathsMatchRegexp(t *testing.T) {
	cases := []string{
		"os.Open(\"a\")os.Open(\"b\") pos.Open(\"c\") xos.ReadFile(\"d\") ioutil.ReadFile(\"e\") _os.Stat(\"f\")",
		"os.Open(\"os.Open(\\\"x\\\")\") os.OpenFile(\"g\", 0, 0) os.Open (\"h\") os.Open(\n\t\"i\")",
		"Paths: []string{\"a\", \"b\"} xPaths: []string{\"c\"} Paths:[]string{`d`}",
		"filepath.Join(\"a\", \"b\") afilepath.Join(\"c\") filepath.Join(\"/abs\", \"x\") filepath.Join(dir, \"x\") filepath.Join(\"a\", dir)",
		"os.Open(`raw`) os.Open(`/abs`) ioutil.ReadDir(\"z\") os.DirFS(\".\") os.Lstat(\"\")",
		"os.os.Open(\"a\") ioutil.os.Open(\"b\") os.",
		"",
	}
	cases = append(cases, literalSources(t)...)
	for i, src := range cases {
		if got, want := literalPaths(src), literalPathsRegexp(src); !slices.Equal(got, want) {
			t.Fatalf("case %d (%.60q): got %q, want %q", i, src, got, want)
		}
	}
}
