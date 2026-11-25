package conformance

import "strings"

func pl(name, category, tags, rules, summary string, files ...string) gen {
	g := golangci("peers/"+name, category, "peers "+tags, rules, summary, files...)
	for i := 3; i < len(g.files); i += 2 {
		g.files[i] = T(g.files[i])
	}
	return g
}

func peerLintScenarios() []gen {
	out := concat(peerNolint(), peerForbidCall(), peerDenyImport(), peerNoInit(), peerPatches(), peerExclusions(), peerTypedExclusions())
	for i := range out {
		if d, ok := peerLintDivergences[out[i].name]; ok {
			out[i].diverge, out[i].class = "golangci-lint="+d[0], "vxlint="+d[1]+" golangci-lint="+d[2]
		}
	}
	for _, g := range out {
		if g.name == "peers/forbid-call/line-directive" {
			g.name += "-physical"
			g.args = "-physical-positions"
			g.summary = "with -physical-positions a //line directive does not move the reported position"
			g.diverge, g.class = "golangci-lint=physical-positions", "vxlint=findings golangci-lint=findings"
			out = append(out, g)
			break
		}
	}
	return out
}

var peerLintDivergences = map[string][3]string{
	"peers/new-code/no-prefix":                  {"patch-path-forms", "findings", "clean"},
	"peers/new-code/tab-after-path":             {"patch-path-forms", "findings", "clean"},
	"peers/forbid-call/line-directive-physical": {"physical-positions", "findings", "findings"},
	"peers/forbid-call/space-in-dir":            {"folder-names", "findings", "error"},
	"peers/forbid-call/unicode-package-dir":     {"folder-names", "findings", "error"},
}

func peerNolint() []gen {
	var out []gen
	for _, c := range []struct {
		name, directive, category, summary string
	}{
		{"colon-space", "//nolint: gochecknoinits", Success, "a space after the colon of a //nolint"},
		{"trailing-comma", "//nolint:gochecknoinits,", Success, "a trailing comma in a //nolint list"},
		{"trailing-space", "//nolint:gochecknoinits ", Success, "trailing spaces after a //nolint"},
		{"upper-linter", "//nolint:GOCHECKNOINITS", Edge, "an upper-case linter name in a //nolint"},
		{"double-slash-reason", "//nolint:gochecknoinits//reason", Edge, "a reason glued to the linter with //"},
		{"tab-after-slashes", "//→nolint:gochecknoinits", Edge, "a tab after the slashes of a //nolint"},
		{"all-and-name", "//nolint:all,gochecknoinits", Success, "all and a linter name together"},
		{"reason-with-nolint", "//nolint:gochecknoinits // nolint:errcheck", Success, "a reason that mentions another nolint"},
		{"two-linters-first-wrong", "//nolint:errcheck,gochecknoinits", Success, "the named linter second in the list"},
		{"empty-list", "//nolint:", Edge, "a //nolint with an empty linter list"},
		{"colon-only-space", "//nolint: ", Edge, "a //nolint with only spaces after the colon"},
		{"dash-reason", "//nolint:gochecknoinits - legacy", Finding, "a reason after a dash"},
		{"prose-before", "// TODO //nolint:gochecknoinits", Finding, "a directive that follows prose in a comment is plain text"},
		{"prose-mention", "// see nolint:gochecknoinits", Finding, "a comment that mentions the directive"},
		{"two-slashes-space", "// //nolint:gochecknoinits", Success, "a directive inside a commented-out comment"},
		{"three-slashes", "///nolint:gochecknoinits", Edge, "three slashes before nolint"},
		{"nolint-lower-all-upper", "//nolint:ALL", Edge, "an upper-case all"},
		{"unknown-linter-name", "//nolint:nosuchlinter", Finding, "an unknown linter name suppresses nothing"},
		{"dotted-name", "//nolint:gochecknoinits.x", Edge, "a linter name followed by a dotted suffix"},
		{"semicolon-list", "//nolint:errcheck;gochecknoinits", Edge, "a list separated by a semicolon"},
		{"space-list", "//nolint:errcheck gochecknoinits", Edge, "a list separated by a space"},
	} {
		out = append(out, pl("nolint/form-"+c.name, c.category, "nolint no-init", "no-init", c.summary, "a.go", "package m\n\nfunc init() {} "+c.directive+"\n"))
	}
	for _, c := range []struct {
		name, src, category, summary string
	}{
		{"eof-no-newline", "package m\n\nfunc init() {} //nolint:gochecknoinits", Success, "a //nolint on the last line with no final newline"},
		{"crlf", "package m\r\n\r\nfunc init() {} //nolint:gochecknoinits\r\n", Success, "a //nolint in a CRLF file"},
		{"crlf-unused", "package m\r\n\r\nfunc init() {}\r\n", Finding, "an init in a CRLF file"},
		{"in-string", "package m\n\nvar s = \"//nolint:gochecknoinits\"\n\nfunc init() {}\n", Finding, "a //nolint inside a string literal"},
		{"in-raw-string", "package m\n\nvar s = §\n//nolint:gochecknoinits\n§\n\nfunc init() {}\n", Finding, "a //nolint inside a raw string"},
		{"block-above", "package m\n\n/* //nolint:gochecknoinits */\nfunc init() {}\n", Finding, "a //nolint inside a block comment above the function"},
		{"two-comments-above", "package m\n\n//nolint:gochecknoinits\n// init does nothing.\nfunc init() {}\n", Success, "a //nolint at the top of a two-line doc comment"},
		{"blank-between", "package m\n\n//nolint:gochecknoinits\n\nfunc init() {}\n", Finding, "a //nolint separated from the function by a blank line"},
		{"body-line", "package m\n\nfunc init() {\n→println() //nolint:gochecknoinits\n}\n", Finding, "a //nolint on a line in the body of an init"},
		{"signature-line-multi", "package m\n\nfunc init() { //nolint:gochecknoinits\n→println()\n}\n", Success, "a //nolint after the opening brace"},
		{"two-inits-one-directive", "package m\n\nfunc init() {} //nolint:gochecknoinits\n\nfunc init() {}\n", Finding, "a //nolint on one of two inits"},
		{"same-line-two-inits", "package m\n\nfunc a() {}; func init() {} //nolint:gochecknoinits\n", Success, "a //nolint after a function and an init on one line"},
		{"var-decl-above", "package m\n\n//nolint:gochecknoinits\nvar x = 1\n\nfunc init() {}\n", Finding, "a //nolint above another declaration"},
		{"group-above", "package m\n\n//nolint:gochecknoinits\nvar (\n→x = 1\n)\n\nfunc init() {}\n", Finding, "a //nolint above a var group"},
		{"file-top-block", "//nolint:gochecknoinits\n\npackage m\n\nfunc init() {}\n", Edge, "a //nolint above the package clause with a blank line"},
		{"package-doc", "// Package m does things.\n//\n//nolint:gochecknoinits\npackage m\n\nfunc init() {}\n", Success, "a //nolint in the package doc comment"},
		{"generic-neighbour", "package m\n\nfunc G[T any](t T) T { return t }\n\nfunc init() {} //nolint:gochecknoinits\n", Success, "a //nolint after a generic function"},
		{"method-named-init", "package m\n\ntype T struct{}\n\nfunc (T) init() {} //nolint:gochecknoinits\n", Success, "a //nolint on a method named init"},
		{"nolint-all-uppercase-slashes", "package m\n\nfunc init() {} // NOLINT\n", Finding, "an upper-case NOLINT comment"},
		{"nolint-bare-reason", "package m\n\nfunc init() {} //nolint // reason only\n", Success, "a bare //nolint with a reason"},
	} {
		out = append(out, pl("nolint/place-"+c.name, c.category, "nolint no-init", "no-init", c.summary, "a.go", c.src))
	}
	for _, c := range []struct {
		name, src, category, summary string
	}{
		{"multiline-call-first", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println( //nolint:forbidigo\n→→1,\n→)\n}\n", Success, "a //nolint on the first line of a multi-line call"},
		{"multiline-call-arg", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println(\n→→1, //nolint:forbidigo\n→)\n}\n", Finding, "a //nolint on an argument line of a multi-line call"},
		{"multiline-call-close", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println(\n→→1,\n→) //nolint:forbidigo\n}\n", Finding, "a //nolint on the closing line of a multi-line call"},
		{"if-header", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→if n, _ := fmt.Println(); n > 0 { //nolint:forbidigo\n→}\n}\n", Success, "a //nolint on an if header that holds the call"},
		{"if-body-line", "package m\n\nimport \"fmt\"\n\nfunc F(b bool) {\n→if b { //nolint:forbidigo\n→→fmt.Println()\n→}\n}\n", Finding, "a //nolint on an if line does not cover its body"},
		{"for-header", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→for i := 0; i < 1; i++ { //nolint:forbidigo\n→→fmt.Println()\n→}\n}\n", Finding, "a //nolint on a for line does not cover its body"},
		{"case-clause", "package m\n\nimport \"fmt\"\n\nfunc F(n int) {\n→switch n {\n→case 1: //nolint:forbidigo\n→→fmt.Println()\n→}\n}\n", Finding, "a //nolint on a case line does not cover its body"},
		{"method-above", "package m\n\nimport \"fmt\"\n\ntype T struct{}\n\n//nolint:forbidigo\nfunc (T) M() {\n→fmt.Println()\n}\n", Success, "a //nolint above a method covers its body"},
		{"type-above", "package m\n\nimport \"fmt\"\n\n//nolint:forbidigo\ntype T struct{}\n\nfunc F() { fmt.Println() }\n", Finding, "a //nolint above a type leaves a later function reported"},
		{"var-above", "package m\n\nimport \"fmt\"\n\n//nolint:forbidigo\nvar P = fmt.Println\n", Success, "a //nolint above a var declaration"},
		{"var-group-line", "package m\n\nimport \"fmt\"\n\nvar (\n→A = 1\n→P = fmt.Println //nolint:forbidigo\n)\n", Success, "a //nolint on a line of a var group"},
		{"literal-line", "package m\n\nimport \"fmt\"\n\nvar L = []func(...any) (int, error){\n→fmt.Println, //nolint:forbidigo\n→fmt.Print,\n}\n", Finding, "a //nolint on one element of a literal"},
		{"closure-above", "package m\n\nimport \"fmt\"\n\n//nolint:forbidigo\nvar F = func() {\n→fmt.Println()\n}\n", Success, "a //nolint above a var holding a closure"},
		{"go-stmt", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→go fmt.Println() //nolint:forbidigo\n}\n", Success, "a //nolint on a go statement"},
		{"defer-stmt", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→defer fmt.Println() //nolint:forbidigo\n}\n", Success, "a //nolint on a defer statement"},
		{"return-stmt", "package m\n\nimport \"fmt\"\n\nfunc F() (int, error) {\n→return fmt.Println() //nolint:forbidigo\n}\n", Success, "a //nolint on a return statement"},
		{"generic-func-above", "package m\n\nimport \"fmt\"\n\n//nolint:forbidigo\nfunc F[T any](v T) {\n→fmt.Println(v)\n}\n", Success, "a //nolint above a generic function"},
		{"func-line-body", "package m\n\nimport \"context\"\n\nfunc F() { //nolint:forbidigo // reason\n→_ = context.TODO()\n}\n", Finding, "a trailing //nolint on the func line does not cover the body"},
		{"var-group-opener", "package m\n\nimport \"context\"\n\nvar ( //nolint:forbidigo\n→A = context.TODO()\n)\n", Finding, "a trailing //nolint on the opening line of a var group does not cover its specs"},
		{"func-line-same-line", "package m\n\nimport \"context\"\n\nfunc F() { _ = context.TODO() } //nolint:forbidigo\n", Success, "a trailing //nolint covers a one-line function"},
		{"all-lower", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println() //nolint:all\n}\n", Success, "//nolint:all on a forbidden call"},
		{"inside-string", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println(\"//nolint:forbidigo\")\n}\n", Finding, "a //nolint inside the string argument"},
		{"rule-and-linter", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println() //nolint:errcheck,forbidigo // best effort\n}\n", Success, "a list with a reason after it"},
		{"label-above", "package m\n\nimport \"fmt\"\n\nfunc F() {\n//nolint:forbidigo\nL:\n→fmt.Println()\n→goto L\n}\n", Edge, "a //nolint above a label"},
		{"unused-position", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→_ = fmt.Sprint() //nolint:forbidigo\n}\n", Finding, "an unused //nolint:forbidigo is reported once nolint-unused is on"},
	} {
		g := pl("nolint/forbid-"+c.name, c.category, "nolint forbid-call", "forbid-call", c.summary, "a.go", c.src)
		if c.name == "unused-position" {
			g.rules = "forbid-call nolint-unused"
			g.diverge = "golangci-lint=nolint-unused-text"
		}
		out = append(out, g)
	}
	for _, c := range []struct {
		name, src, category, summary string
	}{
		{"spec-line", "package m\n\nimport (\n→\"log\" //nolint:depguard\n→\"strings\"\n)\n\nfunc F() { log.Print(strings.ToUpper(\"\")) }\n", Success, "a //nolint on the import spec line"},
		{"other-spec", "package m\n\nimport (\n→\"log\"\n→\"strings\" //nolint:depguard\n)\n\nfunc F() { log.Print(strings.ToUpper(\"\")) }\n", Finding, "a //nolint on another spec of the group"},
		{"decl-above-group", "package m\n\n//nolint:depguard\nimport (\n→\"log\"\n→\"strings\"\n)\n\nfunc F() { log.Print(strings.ToUpper(\"\")) }\n", Success, "a //nolint above a group covers every spec"},
		{"spec-doc", "package m\n\nimport (\n→//nolint:depguard\n→\"log\"\n)\n\nfunc F() { log.Print() }\n", Success, "a //nolint above one spec inside the group"},
		{"alias-line", "package m\n\nimport l \"log\" //nolint:depguard\n\nfunc F() { l.Print() }\n", Success, "a //nolint on an aliased import"},
	} {
		out = append(out, pl("nolint/import-"+c.name, c.category, "nolint deny-import", "deny-import", c.summary, "a.go", c.src))
	}
	return out
}

func peerForbidCall() []gen {
	var out []gen
	for _, c := range []struct {
		name, category, summary string
		files                   []string
	}{
		{"dot-import", Finding, "fmt.Println through a dot import", []string{"a.go", "package m\n\nimport . \"fmt\"\n\nfunc F() { Println() }\n"}},
		{"alias-two", Finding, "the same call through two aliases", []string{"a.go", "package m\n\nimport (\n→f \"fmt\"\n→g \"fmt\"\n)\n\nfunc F() { f.Println(); g.Println() }\n"}},
		{"method-value", Finding, "a method value taken from the package", []string{"a.go", "package m\n\nimport \"fmt\"\n\nvar fn = fmt.Printf\n\nfunc F() { fn(\"\") }\n"}},
		{"internal-app", Success, "a nested app folder is excluded", []string{"internal/app/a.go", "package app\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"myapp", Finding, "a folder named myapp is not app", []string{"myapp/a.go", "package myapp\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"app-old", Finding, "a folder named app_old is not app", []string{"app_old/a.go", "package old\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"cmd-file", Finding, "a file named cmd.go is not a cmd folder", []string{"cmd.go", "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"upper-cmd", Finding, "a folder named CMD is not cmd", []string{"CMD/a.go", "package cmdx\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"main-go-nested", Success, "a main.go in any folder is excluded", []string{"x/main.go", "package x\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"main-go-upper", Finding, "a file named Main.go is not main.go", []string{"Main.go", "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"xtest", Finding, "a call in an external test package is reported like any other file, as run.tests defaults to true", []string{"a.go", "package m\n", "a_test.go", "package m_test\n\nimport \"fmt\"\n\nfunc f() { fmt.Println() }\n"}},
		{"godoc-example", Success, "a call inside a godoc Example function is skipped, as forbidigo's exclude_godoc_examples defaults to true", []string{"a.go", "package m\n", "a_test.go", "package m_test\n\nimport (\n→\"fmt\"\n→\"testing\"\n)\n\nfunc TestX(t *testing.T) {}\n\nfunc ExampleF() { fmt.Println(1) }\n"}},
		{"godoc-example-method", Finding, "a method named Example is no godoc example", []string{"a.go", "package m\n", "a_test.go", "package m_test\n\nimport (\n→\"fmt\"\n→\"testing\"\n)\n\ntype T struct{}\n\nfunc (T) ExampleF() { fmt.Println(1) }\n\nfunc TestX(t *testing.T) {}\n"}},
		{"whole-file-example", Success, "a whole-file example (one Example, no Test or Benchmark, another declaration) is skipped", []string{"a.go", "package m\n", "a_test.go", "package m_test\n\nimport \"fmt\"\n\nfunc helper() { fmt.Println(1) }\n\nfunc Example() { helper() }\n"}},
		{"testdata-folder", Success, "a call under testdata is not part of the build", []string{"a.go", "package m\n", "testdata/x.go", "package x\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"underscore-folder", Success, "a call under a folder starting with underscore is not part of the build", []string{"a.go", "package m\n", "_x/x.go", "package x\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"dot-folder", Success, "a call under a folder starting with a dot is not part of the build", []string{"a.go", "package m\n", ".x/x.go", "package x\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"vendor-folder", Success, "a call under vendor is not linted", []string{"a.go", "package m\n", "vendor/x/x.go", "package x\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"nested-module", Success, "a call in a nested module is another module", []string{"a.go", "package m\n", "sub/go.mod", "module example.com/sub\n\ngo 1.24\n", "sub/x.go", "package sub\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"generated-trailing", Finding, "a generated marker after code does not mark the file", []string{"a.go", "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n\n// Code generated by gen. DO NOT EDIT.\n"}},
		{"generated-crlf", Success, "a generated header in a CRLF file", []string{"a.go", "// Code generated by gen. DO NOT EDIT.\r\n\r\npackage m\r\n\r\nimport \"fmt\"\r\n\r\nfunc F() { fmt.Println() }\r\n"}},
		{"generated-go-prefix", Success, "a generated header written as go:generate-style text", []string{"a.go", "// Code generated by go generate; DO NOT EDIT.\n\npackage m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"generated-licence-first", Success, "a generated header after a licence comment", []string{"a.go", "// Licence text.\n\n// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"generated-in-doc", Finding, "a generated phrase in the package doc is not a header", []string{"a.go", "// Package m has Code generated by hand, DO NOT EDIT.\npackage m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"bom-file", Finding, "a file with a byte order mark", []string{"a.go", "\ufeffpackage m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"cgo-println", Finding, "a call next to cgo preamble text", []string{"a.go", "package m\n\n/*\n#include <stdio.h>\n*/\nimport \"C\"\n\nimport \"fmt\"\n\nfunc F() { fmt.Println(C.EOF) }\n"}},
		{"line-directive", Finding, "a //line directive moves the reported position", []string{"a.go", "package m\n\nimport \"fmt\"\n\n//line other.go:100\nfunc F() { fmt.Println() }\n"}},
		{"unicode-package-dir", Finding, "a folder with a non-ASCII name", []string{"café/a.go", "package cafe\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"space-in-dir", Finding, "a folder name with a space", []string{"a b/a.go", "package ab\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"}},
		{"many-in-one-line", Finding, "several forbidden calls on one line report one finding", []string{"a.go", "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println(); fmt.Print(); fmt.Printf(\"\") }\n"}},
		{"sprint-not-forbidden", Success, "fmt.Sprint and fmt.Errorf are not forbidden", []string{"a.go", "package m\n\nimport \"fmt\"\n\nfunc F() (string, error) { return fmt.Sprint(1), fmt.Errorf(\"x\") }\n"}},
		{"print-prefix-match", Finding, "fmt.Printf matches the Print prefix pattern", []string{"a.go", "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Printf(\"%d\", 1) }\n"}},
		{"fscan-not-print", Success, "fmt.Fscan is not a print call", []string{"a.go", "package m\n\nimport (\n→\"fmt\"\n→\"io\"\n)\n\nfunc F(r io.Reader) { _, _ = fmt.Fscan(r) }\n"}},
		{"interface-method", Success, "a method named Println on a local type", []string{"a.go", "package m\n\ntype W interface{ Println() }\n\nfunc F(w W) { w.Println() }\n"}},
		{"struct-field-func", Success, "a call through a field named fmt", []string{"a.go", "package m\n\ntype T struct{ fmt interface{ Println() } }\n\nfunc F(t T) { t.fmt.Println() }\n"}},
	} {
		g := pl("forbid-call/"+c.name, c.category, "forbid-call", "forbid-call", c.summary, c.files...)
		out = append(out, g)
	}
	return out
}

func peerDenyImport() []gen {
	var out []gen
	for _, c := range []struct {
		name, category, summary string
		files                   []string
	}{
		{"log-twice-groups", Finding, "log imported in two groups of one file", []string{"a.go", "package m\n\nimport \"log\"\n\nimport l \"log\"\n\nfunc F() { log.Print(); l.Print() }\n"}},
		{"nested-cmd", Success, "log under a nested cmd folder is allowed", []string{"internal/cmd/x/x.go", "package x\n\nimport \"log\"\n\nfunc F() { log.Print() }\n"}},
		{"cmd-prefix-folder", Finding, "log under a folder named cmdline is not cmd", []string{"cmdline/x.go", "package x\n\nimport \"log\"\n\nfunc F() { log.Print() }\n"}},
		{"main-package-outside-cmd", Finding, "log in a main package outside cmd", []string{"main.go", "package main\n\nimport \"log\"\n\nfunc main() { log.Print() }\n"}},
		{"test-in-cmd", Success, "log in a test file under cmd", []string{"cmd/x/x.go", "package x\n", "cmd/x/x_test.go", "package x\n\nimport \"log\"\n\nfunc f() { log.Print() }\n"}},
		{"xtest-log", Finding, "log in an external test package", []string{"a.go", "package m\n", "a_test.go", "package m_test\n\nimport \"log\"\n\nfunc f() { log.Print() }\n"}},
		{"slog-with-log", Finding, "log next to log/slog reports only log", []string{"a.go", "package m\n\nimport (\n→\"log\"\n→\"log/slog\"\n)\n\nfunc F() { log.Print(); slog.Info(\"\") }\n"}},
		{"slog-subpath", Success, "an import whose path ends in /log but not equal to log", []string{"a.go", "package m\n\nimport \"example.com/m/log\"\n\nfunc F() { log.X() }\n", "log/log.go", "package log\n\n// X is a stub.\nfunc X() {}\n"}},
		{"log-in-testdata", Success, "log under testdata is not part of the build", []string{"a.go", "package m\n", "testdata/x.go", "package x\n\nimport \"log\"\n\nfunc F() { log.Print() }\n"}},
		{"log-generated-trailing", Finding, "a trailing generated marker leaves log reported", []string{"a.go", "package m\n\nimport \"log\"\n\nfunc F() { log.Print() }\n\n// Code generated by gen. DO NOT EDIT.\n"}},
		{"log-build-tag-off", Success, "log in a file excluded by a build tag", []string{"a.go", "package m\n", "b.go", "//go:build integration\n\npackage m\n\nimport \"log\"\n\nfunc F() { log.Print() }\n"}},
		{"log-suffix-windows", Success, "log in a _windows.go file on linux", []string{"a.go", "package m\n", "b_windows.go", "package m\n\nimport \"log\"\n\nfunc F() { log.Print() }\n"}},
		{"log-cgo", Finding, "log in a cgo file", []string{"a.go", "package m\n\n// #include <stdlib.h>\nimport \"C\"\n\nimport \"log\"\n\nfunc F() { C.free(nil); log.Print() }\n"}},
		{"log-line-directive", Finding, "log after a //line directive", []string{"a.go", "package m\n\n//line other.go:50\nimport \"log\"\n\nfunc F() { log.Print() }\n"}},
		{"log-crlf", Finding, "log in a CRLF file", []string{"a.go", "package m\r\n\r\nimport \"log\"\r\n\r\nfunc F() { log.Print() }\r\n"}},
		{"log-single-line-group", Finding, "log in a one-line import group", []string{"a.go", "package m\n\nimport (\"log\"; \"strings\")\n\nfunc F() { log.Print(strings.ToUpper(\"\")) }\n"}},
		{"log-unused-blank", Finding, "a blank import of log in a test file", []string{"a.go", "package m\n", "a_test.go", "package m\n\nimport _ \"log\"\n"}},
	} {
		out = append(out, pl("deny-import/"+c.name, c.category, "deny-import", "deny-import", c.summary, c.files...))
	}
	return out
}

func peerNoInit() []gen {
	var out []gen
	for _, c := range []struct {
		name, category, summary string
		files                   []string
	}{
		{"init-in-xtest-only", Finding, "an init in an external test package", []string{"a.go", "package m\n", "a_test.go", "package m_test\n\nfunc init() {}\n"}},
		{"init-with-params-invalid", Failure, "an init with parameters is a type error that no syntax rule sees", []string{"a.go", "package m\n\nfunc init(x int) {}\n"}},
		{"init-var-named", Success, "a variable named init", []string{"a.go", "package m\n\nvar init2 = 1\n"}},
		{"init-label", Success, "a label named init inside a function", []string{"a.go", "package m\n\nfunc F() {\ninit:\n→for {\n→→break init\n→}\n}\n"}},
		{"init-generic-type-method", Success, "a method named init on a generic type", []string{"a.go", "package m\n\ntype L[T any] struct{}\n\nfunc (L[T]) init() {}\n"}},
		{"init-nested-closure", Success, "a closure assigned to a variable named init", []string{"a.go", "package m\n\nfunc F() {\n→init := func() {}\n→init()\n}\n"}},
		{"init-in-ignored-tag", Success, "an init in a file excluded by a tag expression", []string{"a.go", "package m\n", "b.go", "//go:build !linux && !darwin\n\npackage m\n\nfunc init() {}\n"}},
		{"init-in-linux-test-suffix", Finding, "an init in a _linux_test.go file", []string{"a.go", "package m\n", "a_linux_test.go", "package m\n\nfunc init() {}\n"}},
		{"init-semicolon-package", Finding, "an init on the package line", []string{"a.go", "package m; func init() {}\n"}},
		{"init-after-bom", Finding, "an init in a file with a byte order mark", []string{"a.go", "\ufeffpackage m\n\nfunc init() {}\n"}},
		{"init-doc-generated-mention", Finding, "a doc comment that mentions the generated phrase", []string{"a.go", "package m\n\n// init is not Code generated by anything, DO NOT EDIT.\nfunc init() {}\n"}},
		{"init-two-packages", Finding, "an init in each of two packages", []string{"a.go", "package m\n\nfunc init() {}\n", "b/b.go", "package b\n\nfunc init() {}\n"}},
		{"init-unicode-file-name", Finding, "an init in a file with a unicode name", []string{"é.go", "package m\n\nfunc init() {}\n"}},
		{"init-file-dash", Finding, "an init in a file with dashes in the name", []string{"a-b-c.go", "package m\n\nfunc init() {}\n"}},
		{"init-no-newline-eof", Finding, "an init at the end of a file with no newline", []string{"a.go", "package m\n\nfunc init() {}"}},
		{"init-ignore-tag-plus", Success, "an init under a legacy ignore line and go:build", []string{"a.go", "package m\n", "b.go", "//go:build ignore\n// +build ignore\n\npackage m\n\nfunc init() {}\n"}},
		{"init-in-underscore-file", Success, "an init in a file starting with an underscore", []string{"a.go", "package m\n", "_b.go", "package m\n\nfunc init() {}\n"}},
		{"init-in-dot-file", Success, "an init in a file starting with a dot", []string{"a.go", "package m\n", ".b.go", "package m\n\nfunc init() {}\n"}},
		{"init-in-vendor", Success, "an init under a vendor folder", []string{"a.go", "package m\n", "vendor/x/x.go", "package x\n\nfunc init() {}\n"}},
	} {
		g := pl("no-init/"+c.name, c.category, "no-init", "no-init", c.summary, c.files...)
		if c.name == "init-with-params-invalid" {
			g.category = Edge
		}
		out = append(out, g)
	}
	return out
}

func peerPatches() []gen {
	base := "// Package m is a fixture.\npackage m\n\nfunc init() {}\n\n// F is a function.\nfunc F() {}\n\nfunc init() {}\n"
	two := "// Package m is a fixture.\npackage m\n\nfunc init() {}\n\n// F is a function.\nfunc F() {}\n\nfunc init() {}\n\nfunc init() {}\n"
	var out []gen
	for _, c := range []struct {
		name, category, summary, a, patch string
		extra                             []string
	}{
		{"no-count", Finding, "a hunk header without counts", base, "--- a/a.go\n+++ b/a.go\n@@ -8,0 +9 @@\n+func init() {}\n", nil},
		{"crlf-patch", Edge, "a patch with CRLF line endings", base, "--- a/a.go\r\n+++ b/a.go\r\n@@ -8,0 +9,1 @@\r\n+func init() {}\r\n", nil},
		{"no-newline-marker", Finding, "a patch with a no-newline marker", base, "--- a/a.go\n+++ b/a.go\n@@ -8,0 +9,1 @@\n+func init() {}\n\\ No newline at end of file\n", nil},
		{"no-prefix", Edge, "a patch whose paths have no a/ and b/ prefix", base, "--- a.go\n+++ a.go\n@@ -8,0 +9,1 @@\n+func init() {}\n", nil},
		{"two-hunks", Finding, "a patch with two hunks", two, "--- a/a.go\n+++ b/a.go\n@@ -3,0 +4,1 @@\n+func init() {}\n@@ -8,0 +10,1 @@\n+func init() {}\n", nil},
		{"two-hunks-one-old", Finding, "a patch where the middle init is old", two, "--- a/a.go\n+++ b/a.go\n@@ -8,0 +9,2 @@\n+func init() {}\n+\n", nil},
		{"context-lines", Finding, "a patch with context lines around the added line", base, "--- a/a.go\n+++ b/a.go\n@@ -6,3 +6,4 @@\n // F is a function.\n func F() {}\n \n+func init() {}\n", nil},
		{"modified-line", Finding, "a patch that modifies a line in place", base, "--- a/a.go\n+++ b/a.go\n@@ -9 +9 @@\n-func init() { }\n+func init() {}\n", nil},
		{"new-file", Finding, "a patch that adds a whole file", base, "--- /dev/null\n+++ b/b.go\n@@ -0,0 +1,3 @@\n+package m\n+\n+func init() {}\n", []string{"b.go", "package m\n\nfunc init() {}\n"}},
		{"new-file-no-header-prefix", Finding, "a new-file patch with a git header", base, "diff --git a/b.go b/b.go\nnew file mode 100644\nindex 0000000..1111111\n--- /dev/null\n+++ b/b.go\n@@ -0,0 +1,3 @@\n+package m\n+\n+func init() {}\n", []string{"b.go", "package m\n\nfunc init() {}\n"}},
		{"rename-only", Success, "a pure rename has no added lines", base, "diff --git a/old.go b/a.go\nsimilarity index 100%\nrename from old.go\nrename to a.go\n", nil},
		{"mode-change", Success, "a mode change has no added lines", base, "diff --git a/a.go b/a.go\nold mode 100644\nnew mode 100755\n", nil},
		{"empty-patch", Success, "an empty patch has no new code", base, "", nil},
		{"other-file", Success, "a patch for a file that is not in the module", base, "--- a/z.go\n+++ b/z.go\n@@ -1,0 +2,1 @@\n+func init() {}\n", nil},
		{"deleted-file-other", Finding, "a patch that deletes another file and adds a line here", base, "diff --git a/old.go b/old.go\ndeleted file mode 100644\n--- a/old.go\n+++ /dev/null\n@@ -1,3 +0,0 @@\n-package m\n-\n-func init() {}\n--- a/a.go\n+++ b/a.go\n@@ -8,0 +9,1 @@\n+func init() {}\n", nil},
		{"hunk-count-zero-start", Finding, "an addition at the top of the file", "package m\n\nfunc init() {}\n", "--- a/a.go\n+++ b/a.go\n@@ -0,0 +1,3 @@\n+package m\n+\n+func init() {}\n", nil},
		{"lines-beyond-file", Success, "a hunk beyond the end of the file", base, "--- a/a.go\n+++ b/a.go\n@@ -20,0 +21,1 @@\n+func init() {}\n", nil},
		{"unrelated-hunk-text", Finding, "a patch with a section heading after the hunk header", base, "--- a/a.go\n+++ b/a.go\n@@ -8,0 +9,1 @@ func F() {}\n+func init() {}\n", nil},
		{"tab-after-path", Finding, "a patch with a timestamp after the path", base, "--- a/a.go\t2024-01-01 00:00:00\n+++ b/a.go\t2024-01-02 00:00:00\n@@ -8,0 +9,1 @@\n+func init() {}\n", nil},
		{"added-comment-line", Success, "an added line that holds no finding", base, "--- a/a.go\n+++ b/a.go\n@@ -6,0 +7,1 @@\n+// F is a function.\n", nil},
		{"only-removals", Success, "a patch that only removes lines", base, "--- a/a.go\n+++ b/a.go\n@@ -5,2 +4,0 @@\n-\n-func init() {}\n", nil},
		{"multi-line-init-first-line", Finding, "an added first line of a multi-line init", "package m\n\nfunc init() {\n→println()\n}\n", "--- a/a.go\n+++ b/a.go\n@@ -2,0 +3,3 @@\n+func init() {\n+→println()\n+}\n", nil},
		{"multi-line-init-body-line", Edge, "an added body line of a multi-line init", "package m\n\nfunc init() {\n→println()\n}\n", "--- a/a.go\n+++ b/a.go\n@@ -3,0 +4,1 @@\n+→println()\n", nil},
	} {
		files := append([]string{"a.go", T(c.a), "change.patch", T(c.patch)}, c.extra...)
		g := pl("new-code/"+c.name, c.category, "new-code no-init", "no-init", c.summary, files...)
		g.args = "-new-from-patch=change.patch"
		out = append(out, g)
	}
	return out
}

func peerExclusions() []gen {
	gcHead := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n  exclusions:\n    generated: strict\n"
	gcTail := "issues:\n  uniq-by-line: false\n"
	var out []gen
	for _, c := range []struct {
		name, category, summary, vx, gc string
		files                           []string
	}{
		{"glob-subtree", Success, "an anchored glob exclusion for a subtree", "exclude:\n  - legacy/**\n", "    paths:\n      - '^legacy/'\n", []string{"legacy/a.go", "package legacy\n\nfunc init() {}\n"}},
		{"glob-file-suffix", Success, "a path exclusion by file suffix", "exclude-regexp:\n  - '.*\\.pb\\.go$'\n", "    paths:\n      - '.*\\.pb\\.go$'\n", []string{"a.pb.go", "package m\n\nfunc init() {}\n"}},
		{"glob-other-file-kept", Finding, "a path exclusion leaves a sibling reported", "exclude-regexp:\n  - '.*\\.pb\\.go$'\n", "    paths:\n      - '.*\\.pb\\.go$'\n", []string{"a.pb.go", "package m\n\nfunc init() {}\n", "b.go", "package m\n\nfunc init() {}\n"}},
		{"glob-nested-suffix", Success, "a suffix exclusion in a nested folder", "exclude-regexp:\n  - '.*\\.pb\\.go$'\n", "    paths:\n      - '.*\\.pb\\.go$'\n", []string{"x/y/a.pb.go", "package y\n\nfunc init() {}\n"}},
		{"glob-prefix-not-subtree", Finding, "an exclusion of legacy does not cover legacy2", "exclude-regexp:\n  - 'legacy/'\n", "    paths:\n      - legacy/\n", []string{"legacy2/a.go", "package legacy2\n\nfunc init() {}\n"}},
		{"regexp-nested-same-name", Success, "an unanchored exclusion of legacy also covers a nested legacy folder", "exclude-regexp:\n  - 'legacy/'\n", "    paths:\n      - legacy/\n", []string{"x/legacy/a.go", "package legacy\n\nfunc init() {}\n"}},
		{"rule-by-path", Success, "a rule exclusion by path and linter", "overrides:\n  - files: [\"legacy/**\"]\n    rules: {no-init: off}\n", "    rules:\n      - path: '^legacy/'\n        linters: [gochecknoinits]\n", []string{"legacy/a.go", "package legacy\n\nfunc init() {}\n"}},
		{"rule-by-path-kept", Finding, "a rule exclusion by path leaves other folders reported", "overrides:\n  - files: [\"legacy/**\"]\n    rules: {no-init: off}\n", "    rules:\n      - path: '^legacy/'\n        linters: [gochecknoinits]\n", []string{"legacy/a.go", "package legacy\n\nfunc init() {}\n", "b.go", "package m\n\nfunc init() {}\n"}},
		{"rule-by-test-files", Success, "a rule exclusion for test files", "overrides:\n  - files: [\"**/*_test.go\"]\n    rules: {no-init: off}\n", "    rules:\n      - path: '_test\\.go$'\n        linters: [gochecknoinits]\n", []string{"a.go", "package m\n", "a_test.go", "package m\n\nfunc init() {}\n"}},
		{"rule-by-text", Edge, "a rule exclusion by message text has no vxlint counterpart", "uniq-by-line: false\n", "    rules:\n      - text: 'don.t use .init. function'\n        linters: [gochecknoinits]\n", []string{"a.go", "package m\n\nfunc init() {}\n"}},
		{"generated-lax-default", Success, "generated files are skipped by default", "uniq-by-line: false\n", "", []string{"a.go", "// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nfunc init() {}\n"}},
		{"override-turns-on", Finding, "an override turns a rule on for a folder", "rules: {no-init: off}\noverrides:\n  - files: [\"strict/**\"]\n    rules: {no-init: error}\n", "", []string{"a.go", "package m\n\nfunc init() {}\n", "strict/b.go", "package strict\n\nfunc init() {}\n"}},
	} {
		vx := "uniq-by-line: false\n" + strings.TrimPrefix(c.vx, "uniq-by-line: false\n")
		gc := gcHead + c.gc + gcTail
		if c.name == "generated-lax-default" {
			gc = strings.Replace(gc, "generated: strict", "generated: lax", 1)
		}
		if c.name == "override-turns-on" {
			gc = "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n  exclusions:\n    rules:\n      - path-except: '^strict/'\n        linters: [gochecknoinits]\n" + gcTail
		}
		files := append(append([]string{}, c.files...), ".vxlint.yml", vx, ".golangci.yml", gc)
		g := pl("exclusions/"+c.name, c.category, "exclusions no-init", "no-init", c.summary, files...)
		out = append(out, g)
	}
	return append(out, peerGeneratedModes()...)
}

func peerGeneratedModes() []gen {
	headers := map[string]string{"marker": "// Code generated by gen. DO NOT EDIT.\n\n", "lax-comment": "// This is an autogenerated file by gen.\n\n"}
	var out []gen
	for _, c := range []struct {
		header, mode, category, summary, diverge, vx, gc string
	}{
		{"marker", "strict", Success, "a file with go/ast's generated marker is skipped under generated: strict", "", "", ""},
		{"marker", "disable", Edge, "golangci-lint reports a file with go/ast's generated marker under generated: disable; vxlint's own rules never do", "generated-modes", "clean", "findings"},
		{"lax-comment", "lax", Edge, "golangci-lint skips a file whose comment only says autogenerated file under generated: lax; vxlint's own rules do not", "generated-modes", "findings", "clean"},
		{"lax-comment", "strict", Finding, "a file whose comment only says autogenerated file is reported under generated: strict", "", "", ""},
		{"lax-comment", "disable", Finding, "a file whose comment only says autogenerated file is reported under generated: disable", "", "", ""},
	} {
		gc := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n  exclusions:\n    generated: " + c.mode + "\nissues:\n  uniq-by-line: false\n"
		g := pl("exclusions/generated-"+c.header+"-"+c.mode, c.category, "exclusions no-init", "no-init", c.summary,
			"a.go", headers[c.header]+"package m\n\nfunc init() {}\n", ".vxlint.yml", "uniq-by-line: false\n", ".golangci.yml", gc)
		if c.diverge != "" {
			g.diverge, g.class = "golangci-lint="+c.diverge, "vxlint="+c.vx+" golangci-lint="+c.gc
		}
		out = append(out, g)
	}
	return out
}

func peerTypedExclusions() []gen {
	body := func(pkg, fn string) string {
		return "package " + pkg + "\n\nimport \"os\"\n\nfunc " + fn + "() { os.Remove(\"x\") }\n\nfunc init() {}\n"
	}
	head := "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck, gochecknoinits]\n  exclusions:\n    generated: strict\n    presets: []\n    rules:\n"
	tail := "issues:\n  uniq-by-line: false\n"
	var out []gen
	for _, c := range []struct {
		name, category, summary, rule string
	}{
		{"path-test-files", Finding, "a path rule for a typed linter drops its findings in test files", "      - path: '_test\\.go'\n        linters: [errcheck]\n"},
		{"path-native-test-files", Finding, "a path rule for a native linter drops its findings in test files", "      - path: '_test\\.go'\n        linters: [gochecknoinits]\n"},
		{"path-both-linters", Finding, "a path rule that names a typed and a native linter", "      - path: '_test\\.go'\n        linters: [errcheck, gochecknoinits]\n"},
		{"path-except", Finding, "a path-except rule keeps the typed findings of test files only", "      - path-except: '_test\\.go'\n        linters: [errcheck]\n"},
		{"path-folder", Finding, "a folder path rule for a typed linter", "      - path: '^sub/'\n        linters: [errcheck]\n"},
		{"path-unanchored", Finding, "an unanchored path matches inside the slash path", "      - path: 'sub/b\\.go'\n        linters: [errcheck]\n"},
		{"path-dot-prefix", Finding, "a path that starts with ./ matches nothing", "      - path: './a.go'\n        linters: [errcheck]\n"},
		{"text", Finding, "a text rule for a typed linter", "      - text: 'not checked'\n        linters: [errcheck]\n"},
		{"text-case", Finding, "a text rule is case sensitive", "      - text: 'NOT CHECKED'\n        linters: [errcheck]\n"},
		{"text-anchored", Finding, "a text rule anchored at the start of the message", "      - text: '^Error return'\n        linters: [errcheck]\n"},
		{"text-miss", Finding, "a text rule that matches nothing", "      - text: 'zzz'\n        linters: [errcheck]\n"},
		{"text-native", Finding, "a text rule for a native linter", "      - text: 'init'\n        linters: [gochecknoinits]\n"},
		{"text-no-linters", Finding, "a text rule with a path and no linters drops every linter", "      - text: 'init'\n        path: '_test\\.go'\n"},
		{"source", Finding, "a source rule for a typed linter", "      - source: 'os\\.Remove'\n        linters: [errcheck]\n"},
		{"source-case", Finding, "a source rule is case sensitive", "      - source: 'OS\\.REMOVE'\n        linters: [errcheck]\n"},
		{"source-anchored", Finding, "a source rule anchored at the start of the line", "      - source: '^func F'\n        linters: [errcheck]\n"},
		{"source-native", Finding, "a source rule for a native linter", "      - source: 'func init'\n        linters: [gochecknoinits]\n"},
		{"path-and-text", Finding, "a path and a text together must both match", "      - path: '_test\\.go'\n        text: 'not checked'\n        linters: [errcheck]\n"},
		{"path-and-source", Finding, "a path and a source together must both match", "      - path: '^sub/'\n        source: 'os\\.Remove'\n        linters: [errcheck]\n"},
		{"two-rules", Finding, "two rules for two folders", "      - path: '_test\\.go'\n        linters: [errcheck]\n      - path: '^sub/'\n        linters: [gochecknoinits]\n"},
		{"unknown-linter", Finding, "a rule that names a linter that is not enabled matches nothing", "      - path: '_test\\.go'\n        linters: [nosuch]\n"},
		{"upper-linter", Finding, "a linter name is case sensitive", "      - path: '_test\\.go'\n        linters: [ErrCheck]\n"},
		{"all-files", Success, "a rule that covers every file", "      - path: '\\.go$'\n        linters: [errcheck, gochecknoinits]\n"},
	} {
		out = append(out, pl("typed-exclusions/"+c.name, c.category, "exclusions errcheck read-through", "", c.summary,
			"a.go", body("m", "F"), "a_test.go", body("m", "G"), "sub/b.go", body("sub", "F"), ".golangci.yml", head+c.rule+tail))
	}
	for _, c := range []struct{ name, summary, rule, msg string }{
		{"one-field", "a rule with one field is an error", "      - path: '_test\\.go'\n", "at least 2 of (text, source, path[-except], linters) should be set"},
		{"linters-only", "a rule with linters alone is an error", "      - linters: [errcheck]\n", "at least 2 of (text, source, path[-except], linters) should be set"},
		{"path-and-except", "path and path-except together are an error", "      - path: 'a'\n        path-except: 'b'\n        linters: [errcheck]\n", "path and path-except should not be set at the same time"},
		{"bad-text", "a text that does not compile is an error", "      - text: '('\n        linters: [errcheck]\n", "invalid text regex"},
		{"bad-path", "a path that does not compile is an error", "      - path: '('\n        linters: [errcheck]\n", "invalid path regex"},
	} {
		g := pl("typed-exclusions/error-"+c.name, Failure, "exclusions errcheck read-through", "", c.summary,
			"a.go", body("m", "F"), ".golangci.yml", head+c.rule+tail)
		g.expect = []string{"vxlint: " + c.msg, "golangci-lint: " + c.msg}
		out = append(out, g)
	}
	return out
}
