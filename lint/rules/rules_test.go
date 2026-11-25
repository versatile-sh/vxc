package rules_test

import (
	"go/parser"
	"go/token"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
)

func run(t *testing.T, yml, rule, rel, src string) int {
	t.Helper()
	c, err := rules.Parse(".vxlint.yml", []byte(yml))
	if err != nil {
		t.Fatal(err)
	}
	rules, err := rules.Build(c.Options)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel+"/x.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	in := port.File{AST: f, Src: []byte(src), Path: rel + "/x.go", PkgPath: "m/" + rel, Rel: rel, Module: "m"}
	n := 0
	for _, r := range rules {
		if r.Name() == rule {
			r.Check(in, func(token.Pos, string, ...any) { n++ })
			if pr, ok := r.(port.PackageRule); ok {
				pr.CheckPackage(in, func(token.Pos, string, ...any) { n++ })
			}
		}
	}
	return n
}

func TestOptionsChangeWhatTheRulesReport(t *testing.T) {
	const print = "package x\nimport \"fmt\"\nfunc f() { fmt.Println() }\n"
	const clock = "package x\nimport \"time\"\nvar _ = time.Now\n"
	const env = "package x\nimport \"os\"\nvar _ = os.Getenv\n"
	const logimp = "package x\nimport \"log\"\nvar _ = log.Println\n"
	const quote = "package x\nimport \"regexp\"\nfunc f(s string) string { return regexp.QuoteMeta(s) }\n"
	const sprint = "package x\nimport \"fmt\"\nfunc f(n int) string { return fmt.Sprint(n) }\n"
	for _, tc := range []struct {
		name, yml, rule, rel, src string
		want                      int
	}{
		{"forbid-call default", "", "forbid-call", "pkg", print, 1},
		{"forbid-call default skips cmd", "", "forbid-call", "cmd/x", print, 0},
		{"forbid-call exclude-dirs", "options: {forbid-call: {exclude-dirs: [pkg]}}", "forbid-call", "pkg", print, 0},
		{"forbid-call exclude-dirs replaces cmd", "options: {forbid-call: {exclude-dirs: [pkg]}}", "forbid-call", "cmd/x", print, 1},
		{"forbid-call patterns replace", "options: {forbid-call: {patterns: [{match: '^os\\.Exit$', message: m}]}}", "forbid-call", "pkg", print, 0},
		{"forbid-call exclude-files", "options: {forbid-call: {exclude-files: [x.go]}}", "forbid-call", "pkg", print, 0},
		{"clock-seam default", "", "clock-seam", "pkg", clock, 1},
		{"clock-seam allow-dirs", "options: {clock-seam: {allow-dirs: [pkg]}}", "clock-seam", "pkg", clock, 0},
		{"env-root default", "", "env-root", "pkg", env, 1},
		{"env-root allow-dirs", "options: {env-root: {allow-dirs: [pkg]}}", "env-root", "pkg", env, 0},
		{"layout default", "", "layout", "util", "package x\n", 1},
		{"layout forbidden-folders", "options: {layout: {forbidden-folders: [other]}}", "layout", "util", "package x\n", 0},
		{"deny-import default", "", "deny-import", "pkg", logimp, 1},
		{"deny-import skip-dirs default", "", "deny-import", "cmd/x", logimp, 0},
		{"deny-import lists replace", "options: {deny-import: {lists: [{name: n, files: tests, deny: [{pkg: log, message: m}]}]}}", "deny-import", "pkg", logimp, 0},
		{"regexp-on-hot-path default", "", "regexp-on-hot-path", "pkg", quote, 0},
		{"regexp-on-hot-path hot package", "options: {regexp-on-hot-path: {hot: [m/pkg]}}", "regexp-on-hot-path", "pkg", quote, 1},
		{"regexp-on-hot-path hot function", "options: {regexp-on-hot-path: {hot: [m/pkg.f]}}", "regexp-on-hot-path", "pkg", quote, 1},
		{"regexp-on-hot-path other function", "options: {regexp-on-hot-path: {hot: [m/pkg.g]}}", "regexp-on-hot-path", "pkg", quote, 0},
		{"fmt-on-hot-path default", "", "fmt-on-hot-path", "pkg", sprint, 0},
		{"fmt-on-hot-path hot function", "options: {fmt-on-hot-path: {hot: [m/pkg.f]}}", "fmt-on-hot-path", "pkg", sprint, 1},
		{"fmt-on-hot-path other package", "options: {fmt-on-hot-path: {hot: [m/other]}}", "fmt-on-hot-path", "pkg", sprint, 0},
		{"deny-import custom list", "options: {deny-import: {lists: [{name: n, files: sources, skip-dirs: [pkg], deny: [{pkg: log, message: m}]}]}}", "deny-import", "other", logimp, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(t, tc.yml, tc.rule, tc.rel, tc.src); got != tc.want {
				t.Fatalf("findings = %d, want %d", got, tc.want)
			}
		})
	}
}
