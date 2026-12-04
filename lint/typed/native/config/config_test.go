package config_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	upstream "github.com/versatile-sh/vxc/tools/staticcheck/config"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/config"
)

type layout map[string]string

var layouts = map[string]layout{
	"none":            {},
	"leaf":            {"a/b/staticcheck.conf": `initialisms = ["FOO"]`},
	"inherit":         {"staticcheck.conf": `initialisms = ["inherit", "ROOT"]`, "a/staticcheck.conf": `initialisms = ["A", "inherit"]`, "a/b/staticcheck.conf": `dot_import_whitelist = ["inherit", "x/y"]`},
	"double inherit":  {"a/b/staticcheck.conf": `initialisms = ["inherit", "X", "inherit"]`},
	"repeats":         {"staticcheck.conf": `initialisms = ["ACL", "inherit", "TS", "TS", "X", "TS"]`, "a/b/staticcheck.conf": `http_status_code_whitelist = ["301", "301", "inherit", "500"]`},
	"empty lists":     {"staticcheck.conf": `initialisms = ["ROOT"]`, "a/b/staticcheck.conf": "initialisms = []\ndot_import_whitelist = []\nhttp_status_code_whitelist = []\nchecks = []"},
	"empty file":      {"staticcheck.conf": `initialisms = ["ROOT"]`, "a/b/staticcheck.conf": ""},
	"checks":          {"staticcheck.conf": `checks = ["all", "-ST1003"]`, "a/b/staticcheck.conf": `checks = ["inherit", "-ST1000", "-ST1000"]`},
	"unknown keys":    {"a/b/staticcheck.conf": "foo = 1\ninitialisms = [\"K\"]\n[bar]\nbaz = \"q\""},
	"crlf":            {"a/b/staticcheck.conf": "initialisms = [\"CR\"]\r\nchecks = [\"all\"]\r\n"},
	"directory":       {"staticcheck.conf": `initialisms = ["ROOT"]`, "a/b/staticcheck.conf/x": "not read"},
	"malformed":       {"a/staticcheck.conf": `initialisms = [`},
	"malformed above": {"staticcheck.conf": "initialisms = [\"A\",\n\"B\"", "a/b/staticcheck.conf": `initialisms = ["inherit"]`},
	"wrong type":      {"a/b/staticcheck.conf": `initialisms = "FOO"`},
	"wrong element":   {"a/staticcheck.conf": `http_status_code_whitelist = [200]`},
	"duplicate key":   {"a/b/staticcheck.conf": "initialisms = [\"A\"]\ninitialisms = [\"B\"]"},
}

func build(t *testing.T, l layout) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range l {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func same(t *testing.T, what string, got config.Config, gotErr error, want upstream.Config, wantErr error) {
	t.Helper()
	if (gotErr == nil) != (wantErr == nil) || gotErr != nil && gotErr.Error() != wantErr.Error() {
		t.Fatalf("%s: error %v, upstream %v", what, gotErr, wantErr)
	}
	var gp config.ParseError
	var wp upstream.ParseError
	if errors.As(gotErr, &gp) != errors.As(wantErr, &wp) || gp.Filename != wp.Filename || !reflect.DeepEqual(gp.ParseError, wp.ParseError) {
		t.Fatalf("%s: parse error %#v, upstream %#v", what, gp, wp)
	}
	pairs := [][2][]string{{got.Checks, want.Checks}, {got.Initialisms, want.Initialisms}, {got.DotImportWhitelist, want.DotImportWhitelist}, {got.HTTPStatusCodeWhitelist, want.HTTPStatusCodeWhitelist}}
	for _, p := range pairs {
		if !reflect.DeepEqual(p[0], p[1]) {
			t.Fatalf("%s: %#v, upstream %#v", what, got, want)
		}
	}
}

func TestLoadReadsWhatUpstreamReads(t *testing.T) {
	for name, l := range layouts {
		t.Run(name, func(t *testing.T) {
			root := build(t, l)
			for _, dir := range []string{root, filepath.Join(root, "a"), filepath.Join(root, "a", "b"), filepath.Join(root, "a", "b", "missing")} {
				got, gotErr := config.Load(dir)
				want, wantErr := upstream.Load(dir)
				same(t, dir, got, gotErr, want, wantErr)
			}
		})
	}
}

func TestLoadFailsAsUpstreamOnAnUnreadableFile(t *testing.T) {
	root := build(t, layout{"a/staticcheck.conf": `initialisms = ["A"]`})
	path := filepath.Join(root, "a", "staticcheck.conf")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
	got, gotErr := config.Load(filepath.Dir(path))
	want, wantErr := upstream.Load(filepath.Dir(path))
	if gotErr == nil && os.Geteuid() != 0 {
		t.Fatal("an unreadable file was read")
	}
	same(t, path, got, gotErr, want, wantErr)
}

func TestTheDefaultIsUpstreams(t *testing.T) {
	def := upstream.DefaultConfig
	same(t, "default", config.Default(), nil, def, nil)
	same(t, "settings", config.Settings(nil, nil, nil), nil, def, nil)
	got := config.Settings([]string{}, []string{"inherit"}, nil)
	if got.Initialisms == nil || len(got.Initialisms) != 0 || !reflect.DeepEqual(got.DotImportWhitelist, []string{"inherit"}) || !reflect.DeepEqual(got.HTTPStatusCodeWhitelist, def.HTTPStatusCodeWhitelist) {
		t.Fatalf("settings: %#v", got)
	}
}

func pass(t *testing.T, names ...string) *analysis.Pass {
	t.Helper()
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range names {
		src := "package p\n"
		if dir, line, ok := cutLine(name); ok {
			name, src = dir, "//line "+line+":1\npackage p\n"
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return &analysis.Pass{Fset: fset, Files: files}
}

func cutLine(name string) (string, string, bool) {
	for i := 0; i+1 < len(name); i++ {
		if name[i] == '>' {
			return name[:i], name[i+1:], true
		}
	}
	return "", "", false
}

func TestTheAnalyzerPicksTheDirectoryUpstreamPicks(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	root := build(t, layout{"a/staticcheck.conf": `initialisms = ["A"]`, "b/staticcheck.conf": `initialisms = ["B"]`, "c/staticcheck.conf": `initialisms = [`})
	in := func(parts ...string) string { return filepath.Join(append([]string{root}, parts...)...) }
	cases := map[string][]string{
		"no files":                nil,
		"one file":                {in("a", "x.go")},
		"first file decides":      {in("a", "x.go"), in("b", "y.go")},
		"cached files are passed": {filepath.Join(cache, "go-build", "x.go"), in("b", "y.go")},
		"only cached files":       {filepath.Join(cache, "go-build", "x.go")},
		"a line directive":        {in("a", "x.go") + ">" + in("b", "moved.go")},
		"a line into the cache":   {in("a", "x.go") + ">" + filepath.Join(cache, "x.go"), in("b", "y.go")},
		"an error":                {in("c", "x.go")},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			got, gotErr := config.Analyzer.Run(pass(t, files...))
			want, wantErr := upstream.Analyzer.Run(pass(t, files...))
			var g config.Config
			var w upstream.Config
			if got != nil {
				g = *got.(*config.Config)
			}
			if want != nil {
				w = *want.(*upstream.Config)
			}
			same(t, name, g, text(gotErr), w, text(wantErr))
		})
	}
}

func text(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(err.Error())
}
