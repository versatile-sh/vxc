package conformance

import "strings"

func pp(name, category, tags, summary, src string) gen {
	g := ps("peers/"+name, category, "peers "+tags, summary, T(src))
	return g
}

func peerParserScenarios() []gen {
	var out []gen
	for _, c := range []fmtCase{
		{"generic-ptr-trailing-comma", "a type parameter with a pointer constraint and a trailing comma", "package m\n\ntype C interface{}\n\ntype T[P *C,] struct{}\n"},
		{"generic-ptr-interface", "a pointer constraint inside an interface", "package m\n\ntype C interface{}\n\ntype T[P interface{ *C }] struct{}\n"},
		{"generic-union-ptr", "a union of a pointer and a basic type as a constraint", "package m\n\ntype T[P *int | string] struct{}\n"},
		{"generic-array-length", "an array type whose length is a name", "package m\n\nconst N = 2\n\ntype T [N]int\n\ntype U[P any] [N]P\n"},
		{"generic-alias", "a generic alias with two parameters", "package m\n\ntype A[P any, Q comparable] = map[Q]P\n"},
		{"generic-method-blank", "a method on a generic type with blank type parameters", "package m\n\ntype T[P, Q any] struct{}\n\nfunc (T[_, _]) M() {}\n\nfunc (*T[P, Q]) N() {}\n"},
		{"generic-tilde-slice", "a constraint with a tilde slice", "package m\n\nfunc F[S ~[]E, E any](s S) E { return s[0] }\n"},
		{"generic-instantiate-chain", "instantiation, index and call in one expression", "package m\n\nfunc F[T any](t T) []func() T { return nil }\n\nvar x = F[int](1)[0]()\n"},
		{"generic-multi-index", "an index with several expressions", "package m\n\nfunc F[A, B any]() {}\n\nvar x = F[int, string]\n"},
		{"generic-case-types", "generic types in type switch cases", "package m\n\nfunc F[K comparable, V any](x any) {\n→switch x.(type) {\n→case []K, map[K]V:\n→case func() V:\n→}\n}\n"},
		{"generic-parens-constraint", "a parenthesised constraint (go 69206)", "package m\n\ntype D interface{}\n\ntype A[C ((D)),] struct{}\n"},
		{"stmt-range-int", "a range over an integer with and without a variable", "package m\n\nfunc F() {\n→for range 10 {\n→}\n→for i := range 10 {\n→→_ = i\n→}\n}\n"},
		{"stmt-composite-in-parens", "a composite literal in parentheses in an if header", "package m\n\ntype T struct{ A int }\n\nfunc F(x T) {\n→if x == (T{}) {\n→}\n}\n"},
		{"stmt-composite-slice-range", "a slice literal in a range header", "package m\n\nfunc F() {\n→for _, x := range []int{1, 2} {\n→→_ = x\n→}\n}\n"},
		{"stmt-label-end", "a label before a closing brace and a goto", "package m\n\nfunc F() {\n→goto L\nL:\n}\n"},
		{"stmt-select-forms", "select clauses with receive forms", "package m\n\nfunc F(c chan int) {\n→var x int\n→var ok bool\n→select {\n→case x, ok = <-c:\n→case x := <-c:\n→→_ = x\n→case c <- 1:\n→default:\n→}\n→_, _ = x, ok\n}\n"},
		{"stmt-return-newline", "a return followed by a value on the next line", "package m\n\nfunc F() int {\n→return\n→1\n}\n"},
		{"stmt-leading-plus", "a statement that starts with a plus on the next line", "package m\n\nfunc F(a, b int) {\n→_ = a\n→+b\n}\n"},
		{"stmt-struct-literal-expr", "a struct literal used as an expression statement", "package m\n\nfunc F() {\n→struct{}{}\n}\n"},
		{"stmt-func-literal-call", "a function literal called at top level", "package m\n\nvar _ = func() int { return 1 }()\n"},
		{"stmt-method-expr", "pointer method expressions", "package m\n\ntype T struct{}\n\nfunc (*T) M() {}\n\nvar _ = (*T).M\n"},
		{"stmt-paren-multiline", "a parenthesised expression with a comment before the closing paren (go 74106)", "package m\n\nvar a, b = true, false\n\nvar _ = (a &&\n→b // note\n→)\n"},
		{"stmt-comment-between-selectors", "comments between selector parts", "package m\n\nimport \"os\"\n\nvar _ = os /* a */ . /* b */ Args\n"},
		{"types-chan-nest", "nested channel types", "package m\n\nvar (\n→a chan<- chan int\n→b <-chan <-chan int\n→c chan (<-chan int)\n)\n"},
		{"types-func-variadic-unnamed", "unnamed parameters with a variadic", "package m\n\nvar f func(int, ...string)\n\nfunc g(a, b) {}\n"},
		{"types-struct-tags-embedded", "embedded generic pointers with tags", "package m\n\ntype L[T any] struct{}\n\ntype S struct {\n→*L[int] §json:\"l\"§\n→a, b int; c string \"tag\"\n}\n"},
		{"types-interface-mixed", "an interface with methods and a union", "package m\n\ntype I interface {\n→M()\n→~int | ~string\n→comparable\n}\n"},
		{"lits-numbers", "number literals of every form", "package m\n\nvar X = []any{0o17, 0b1, 0x_1, 1_000, 0x1.8p1, 1i, 0x1p-2i, 07, 0_7, .5e+3}\n"},
		{"lits-unicode-idents", "identifiers from several scripts", "package m\n\nvar ℵ, 日本, 𝒜, ñandú, Ωmega = 1, 2, 3, 4, 5\n"},
		{"lits-rune-escapes", "rune escapes at their limits", "package m\n\nvar X = []rune{'\\x00', '\\xff', '\\377', '\\u00ff', '\\U0010ffff', '\\a', '\\'' }\n"},
		{"lits-string-escapes", "string escapes at their limits", "package m\n\nvar X = \"\\x00\\377\\u00ff\\U0010ffff\\a\\\"\"\n"},
		{"lits-raw-cr", "a raw string that holds a carriage return", "package m\n\nvar X = §a\rb§\n"},
		{"lits-raw-backslash", "a raw string that ends in a backslash", "package m\n\nvar X = §a\\§\n"},
		{"file-package-underscore", "a package named underscore", "package _\n"},
		{"file-package-test-name", "a package named like an external test", "package m_test\n\nvar X = 1\n"},
		{"file-import-forms", "all import forms in one group", "package m\n\nimport (\n→\"a\"\n→. \"b\"\n→_ \"c\"\n→d \"e\"\n)\n"},
		{"file-import-empty", "an empty import group", "package m\n\nimport ()\n"},
		{"file-import-semicolons", "imports separated by semicolons", "package m\n\nimport (\"a\"; \"b\")\n"},
		{"file-comments-before-package", "several comments before the package clause", "// one\n\n/* two */\n\n// three\npackage m\n"},
		{"file-no-newline-comment", "a line comment on the last line with no newline", "package m\n\n// end"},
		{"file-cr-only", "carriage returns as the only line breaks", "package m\r\rvar X = 1\r"},
		{"file-form-feed", "a form feed as white space", "package m\f\nvar X = 1\n"},
		{"deep-parens-valid", "five thousand nested parentheses", "package m\n\nvar X = " + strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000) + "\n"},
		{"deep-blocks-valid", "five hundred nested blocks", "package m\n\nfunc F() {" + strings.Repeat("{", 500) + strings.Repeat("}", 500) + "}\n"},
	} {
		g := pp("valid/"+c.name, Success, "valid", c.summary, c.src)
		if c.name == "file-cr-only" || c.name == "file-form-feed" || c.name == "stmt-paren-multiline" {
			g.category = Edge
		}
		out = append(out, g)
	}
	for _, c := range []fmtCase{
		{"goto-no-label", "a goto without a label (go 70957)", "package m\n\nfunc F() {\n→goto\n}\n"},
		{"fuzz-type-params", "a malformed type parameter list that once panicked resolution (go 64534)", "package p; func _[A\x9d(B](){}\n"},
		{"mixed-params", "named and unnamed parameters mixed", "package m\n\nfunc f(a int, b) {}\n"},
		{"variadic-not-last", "a variadic parameter that is not the last", "package m\n\nfunc f(a ...int, b int) {}\n"},
		{"ellipsis-array-type", "a [...] array outside a composite literal", "package m\n\nvar a [...]int\n"},
		{"defer-no-call", "a defer without a call", "package m\n\nfunc F() {\n→defer F\n}\n"},
		{"go-no-call", "a go statement without a call", "package m\n\nfunc F() {\n→go func() {}\n}\n"},
		{"for-two-clauses", "a for with two clauses", "package m\n\nfunc F() {\n→for i := 0; i < 3 {\n→}\n}\n"},
		{"chained-assign", "a chained assignment", "package m\n\nfunc F() {\n→var x, y, z int\n→x = y = z\n}\n"},
		{"if-short-decl-cond", "a short declaration used as a condition", "package m\n\nfunc F() {\n→if x := 1 {\n→}\n}\n"},
		{"composite-in-if", "a composite literal in an if header without parentheses", "package m\n\ntype T struct{ A int }\n\nfunc F(x T) {\n→if x == T{} {\n→}\n}\n"},
		{"type-assert-outside-switch", "x.(type) outside a switch", "package m\n\nfunc F(v any) {\n→_ = v.(type)\n}\n"},
		{"hex-float-no-exp", "a hexadecimal float without an exponent", "package m\n\nvar X = 0x1.8\n"},
		{"underscore-end", "a number ending in an underscore", "package m\n\nvar X = 1_\n"},
		{"double-underscore", "a number with two underscores in a row", "package m\n\nvar X = 1__0\n"},
		{"binary-digit", "a binary number with a decimal digit", "package m\n\nvar X = 0b12\n"},
		{"exp-no-digits", "an exponent without digits", "package m\n\nvar X = 1e\n"},
		{"hex-no-digits", "a hexadecimal prefix with no digits", "package m\n\nvar X = 0x\n"},
		{"rune-octal-range", "an octal rune escape out of range", "package m\n\nvar X = '\\400'\n"},
		{"rune-short-unicode", "a short unicode escape", "package m\n\nvar X = '\\u12'\n"},
		{"string-surrogate", "a surrogate half in a unicode escape", "package m\n\nvar X = \"\\ud800\"\n"},
		{"string-bad-hex", "a bad hexadecimal escape", "package m\n\nvar X = \"\\xZ1\"\n"},
		{"string-newline", "a newline inside a string", "package m\n\nvar X = \"a\nb\"\n"},
		{"ident-combining-first", "an identifier that starts with a combining mark", "package m\n\nvar \u0301a = 1\n"},
		{"ident-symbol", "an identifier with a symbol character", "package m\n\nvar a€ = 1\n"},
		{"import-two-paths", "two paths in one import spec", "package m\n\nimport \"a\" \"b\"\n"},
		{"import-empty-path", "an empty import path", "package m\n\nimport \"\"\n"},
		{"only-comments", "a file with only comments", "// nothing here\n"},
		{"package-keyword", "a keyword as the package name", "package func\n"},
		{"method-type-params", "type parameters on a method", "package m\n\ntype T struct{}\n\nfunc (T) M[P any]() {}\n"},
		{"unbalanced-bracket", "mismatched bracket kinds", "package m\n\nvar x = [1, 2}\n"},
		{"else-next-line", "else on its own line", "package m\n\nfunc F(b bool) {\n→if b {\n→}\n→else {\n→}\n}\n"},
		{"missing-comma-newline", "a missing comma before a newline in a literal", "package m\n\nvar x = []int{\n→1,\n→2\n}\n"},
		{"deep-parens-exceeded", "more nesting than the parser allows (go 69138)", "package m\n\nvar X = " + strings.Repeat("(", 100100) + "1" + strings.Repeat(")", 100100) + "\n"},
	} {
		g := pp("invalid/"+c.name, Failure, "invalid", c.summary+" is rejected by both", c.src)
		if c.name == "import-empty-path" || c.name == "method-type-params" {
			g.category = Success
		}
		if c.name == "goto-no-label" || strings.HasPrefix(c.name, "deep-parens") || c.name == "fuzz-type-params" || c.name == "ellipsis-array-type" || c.name == "type-assert-outside-switch" {
			g.category = Edge
		}
		out = append(out, g)
	}
	return out
}

func pld(name, category, tags, summary string, files ...string) gen {
	g := ld("peers/"+name, category, "peers "+tags, summary, files...)
	return g
}

func peerLoadScenarios() []gen {
	return []gen{
		pld("ignored-underscore-dot-files", Success, "files", "files starting with an underscore or a dot are ignored", mod("a.go", goFile("m"), "_b.go", goFile("m", "os"), ".c.go", goFile("m", "net"))...),
		pld("constraint-after-package", Success, "build-tags", "a go:build line after the package clause is not a constraint", mod("a.go", goFile("m"), "b.go", "package m\n\n//go:build ignore\n\nimport _ \"os\"\n")...),
		pld("constraint-in-block-comment", Success, "build-tags", "a go:build text inside a block comment is not a constraint", mod("a.go", goFile("m"), "b.go", "/*\n//go:build ignore\n*/\n\npackage m\n\nimport _ \"os\"\n")...),
		pld("constraint-after-code-comment", Success, "build-tags", "a go:build line after another comment block applies", mod("a.go", goFile("m"), "b.go", "// Licence.\n\n//go:build ignore\n\npackage m\n\nimport _ \"os\"\n")...),
		pld("constraint-plus-build-only", Success, "build-tags", "a file with only // +build ignore", mod("a.go", goFile("m"), "b.go", "// +build ignore\n\npackage m\n\nimport _ \"os\"\n")...),
		pld("constraint-mismatch", Edge, "build-tags", "a go:build line and a // +build line that disagree", mod("a.go", goFile("m"), "b.go", "//go:build ignore\n// +build linux\n\npackage m\n\nimport _ \"os\"\n")...),
		pld("constraint-not-ignore", Success, "build-tags", "a negated unix tag under linux", mod("a.go", goFile("m"), "b.go", "//go:build !unix\n\npackage m\n\nimport _ \"os\"\n")...),
		pld("only-non-go-files", Edge, "error", "a folder with only non-Go files named by a pattern", mod("a.go", goFile("m"), "docs/readme.txt", "text\n")...),
		pld("c-files-no-cgo", Edge, "error cgo", "a C source file in a package that does not use cgo", mod("a.go", goFile("m"), "b.c", "int x;\n")...),
		pld("assembly-file", Success, "files", "an assembly file next to Go files", mod("a.go", goFile("m"), "a_amd64.s", "TEXT ·f(SB),0,$0-0\n\tRET\n")...),
		pld("cgo-ldflags-directive", Success, "cgo", "a cgo file with #cgo directives", mod("a.go", goFile("m"), "c.go", "package m\n\n// #cgo linux CFLAGS: -DX=1\n// #cgo LDFLAGS: -lm\n// #include <math.h>\nimport \"C\"\n\n// F calls sqrt.\nfunc F() float64 { return float64(C.sqrt(2)) }\n")...),
		pld("package-underscore-name", Edge, "error", "a package named underscore", mod("a.go", "package _\n")...),
		pld("go-mod-ignore-directive", Edge, "modules", "a go.mod ignore directive excludes a folder from ./...", "go.mod", "module example.com/m\n\ngo 1.25\n\nignore ./legacy\n", "a.go", goFile("m"), "legacy/l.go", goFile("legacy")),
		pld("go-mod-patch-version", Success, "modules", "a go line with a patch version", "go.mod", "module example.com/m\n\ngo 1.24.2\n", "a.go", goFile("m")),
		pld("go-mod-godebug", Success, "modules", "a godebug directive", "go.mod", "module example.com/m\n\ngo 1.24\n\ngodebug panicnil=1\n", "a.go", goFile("m")),
		pld("go-mod-tool", Success, "modules", "a tool directive naming a package of the module", "go.mod", "module example.com/m\n\ngo 1.24\n\ntool example.com/m/cmd/t\n", "a.go", goFile("m"), "cmd/t/t.go", "package main\n\nfunc main() {}\n"),
		pld("major-version-module", Success, "modules", "a module path with a major version suffix", "go.mod", "module example.com/m/v2\n\ngo 1.24\n", "a.go", goFile("m", "example.com/m/v2/sub"), "sub/s.go", goFile("sub")),
		pld("bom-file", Success, "files", "a Go file with a byte order mark", mod("a.go", "\ufeffpackage m\n")...),
		pld("external-test-main", Success, "tests", "an external test package of a main package", mod("main.go", "package main\n\nfunc main() {}\n", "main_test.go", "package main_test\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")...),
		pld("test-package-mismatch", Finding, "error tests", "a test file in another package name", mod("a.go", goFile("m"), "a_test.go", "package other\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")...),
		pld("space-in-file-name", Success, "files", "a file name with a space", mod("a b.go", goFile("m"))...),
		pld("many-packages", Success, "layout", "a tree of five packages with cross imports", mod("a/a.go", goFile("a", "example.com/m/b", "example.com/m/c"), "b/b.go", goFile("b", "example.com/m/d"), "c/c.go", goFile("c", "example.com/m/d"), "d/d.go", goFile("d", "example.com/m/e"), "e/e.go", goFile("e"))...),
		pld("testdata-with-go-files", Success, "layout", "Go files under testdata with an invalid package", mod("a.go", goFile("m"), "testdata/x.go", "not go at all\n")...),
		pld("vendor-folder-go-files", Success, "layout", "Go files under a vendor folder without vendoring", mod("a.go", goFile("m"), "vendor/x/x.go", "package x\n")...),
	}
}

func peerVxtestScenarios() []gen {
	cb := chainBase()
	var out []gen
	add := func(name, category, tags, summary string, change ...string) {
		out = append(out, vt("peers/"+name, category, "peers slow "+tags, summary, cb, change...))
	}
	add("vet-failure-in-test", Finding, "fail vet", "a test with a printf format mismatch fails the vet pass of go test", "d/d_test.go", chain[3].test("\tprintln(fmtMismatch())\n", "fmt")+"\nfunc fmtMismatch() string { return fmt.Sprintf(\"%d\", \"x\") }\n")
	add("chdir-test-subpackage", Success, "pass", "a test that changes directory and reads a file next to it", "d/d_test.go", "package d\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestS(t *testing.T) {\n\tt.Chdir(\"testdata\")\n\tif _, err := os.ReadFile(\"x.txt\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n", "d/testdata/x.txt", "x\n")
	add("chdir-test-missing-file", Finding, "fail", "a test that changes directory to a folder that is missing", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tt.Chdir(\"testdata\")\n}\n")
	add("subtest-failure", Finding, "fail", "a failing subtest of a passing parent", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tt.Run(\"ok\", func(t *testing.T) {})\n\tt.Run(\"bad\", func(t *testing.T) { t.Fatal(\"bad\") })\n}\n")
	add("cleanup-panic", Finding, "fail panic", "a cleanup function that panics", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tt.Cleanup(func() { panic(\"cleanup\") })\n}\n")
	add("benchmark-only", Success, "pass", "a test file with only a benchmark", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc BenchmarkS(b *testing.B) {\n\tfor range b.N {\n\t}\n}\n")
	add("example-without-output", Success, "pass", "an example without an output comment is compiled and not run", "d/d_test.go", "package d\n\nfunc ExampleS() {\n\tpanic(\"never runs\")\n}\n")
	add("example-wrong-output", Finding, "fail", "an example whose output differs from its comment", "d/d_test.go", "package d\n\nimport \"fmt\"\n\nfunc ExampleS() {\n\tfmt.Println(\"a\")\n\t// Output: b\n}\n")
	add("new-package-no-tests", Success, "pass", "a new package without test files", "e/e.go", "package e\n")
	add("new-package-only-benchmark", Success, "pass", "a new package with only a benchmark", "e/e.go", "package e\n", "e/e_test.go", "package e\n\nimport \"testing\"\n\nfunc BenchmarkE(b *testing.B) {}\n")
	add("test-ignored-by-tag", Success, "pass", "a new failing test file excluded by a build tag", "d/extra_test.go", "//go:build integration\n\npackage d\n\nimport \"testing\"\n\nfunc TestExtra(t *testing.T) { t.Fatal() }\n")
	add("test-tag-expression", Finding, "fail", "a new failing test file under a tag that holds", "d/extra_test.go", "//go:build (linux || darwin || windows) && !plan9\n\npackage d\n\nimport \"testing\"\n\nfunc TestExtra(t *testing.T) { t.Fatal() }\n")
	add("test-goos-suffix", Success, "pass", "a failing test file for another operating system", "d/extra_plan9_test.go", "package d\n\nimport \"testing\"\n\nfunc TestExtra(t *testing.T) { t.Fatal() }\n")
	add("go-mod-loop-semantics", Finding, "fail go-mod", "an older go line brings back the shared loop variable and the test notices", "go.mod", gomod("example.com/m")[:strings.Index(gomod("example.com/m"), "go 1.24")]+"go 1.21\n", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tvar fs []func() int\n\tfor i := 0; i < 2; i++ {\n\t\tfs = append(fs, func() int { return i })\n\t}\n\tif fs[0]() != 0 {\n\t\tt.Fatal(fs[0]())\n\t}\n}\n")
	add("t-setenv-and-parallel", Success, "pass", "a test that sets an environment variable", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tt.Setenv(\"X\", \"1\")\n}\n")
	add("fatal-in-goroutine", Finding, "fail", "a goroutine that fails the test after it finished", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tdone := make(chan struct{})\n\tgo func() {\n\t\tdefer close(done)\n\t\tt.Error(\"late\")\n\t}()\n\t<-done\n}\n")
	add("skip-now-after-fail", Finding, "fail skip", "a test that fails and then skips", "d/d_test.go", "package d\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) {\n\tt.Error(\"bad\")\n\tt.SkipNow()\n}\n")
	add("empty-test-file", Success, "pass", "a test file with only a package clause", "d/d_test.go", "package d\n")
	add("test-in-main-package", Finding, "fail", "a failing test in a new main package", "m/main.go", "package main\n\nfunc main() {}\n", "m/main_test.go", "package main\n\nimport \"testing\"\n\nfunc TestMain1(t *testing.T) { t.Fatal() }\n")
	return out
}

var peerDuplicates = map[string]bool{"peers/gofmt/func-type-result-index": true, "peers/gofmt/func-type-result-conversion": true, "peers/gofmt/func-type-result-assert": true, "peers/goimports/missing-template": true, "peers/gofumpt/generated-file": true, "peers/exclusions/rule-by-text": true, "peers/exclusions/override-turns-on": true, "peers/nolint/place-eof-no-newline": true, "peers/nolint/form-two-linters-first-wrong": true, "peers/nolint/forbid-all-lower": true, "peers/no-init/init-no-newline-eof": true, "peers/no-init/init-in-xtest-only": true, "peers/golines/short-line-untouched": true, "peers/gofumpt/empty-around-body": true}

func withoutDuplicates(in []gen) []gen {
	var out []gen
	for _, g := range in {
		if !peerDuplicates[g.name] {
			out = append(out, g)
		}
	}
	return out
}
