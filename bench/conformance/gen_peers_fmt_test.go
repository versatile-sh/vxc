package conformance

import "strings"

func T(s string) string {
	return strings.NewReplacer("→", "\t", "§", "`").Replace(s)
}

func pf(name, peers, tags, summary, src string, extra ...string) gen {
	return gen{name: "peers/" + name, tool: "vxfmt", peers: peers, category: Edge, tags: "vxfmt peers " + tags, summary: summary,
		files: append([]string{"go.mod", gomod("example.com/m"), "a.go", T(src)}, extra...)}
}

func pfFail(name, tags, summary, src string) gen {
	g := pf(name, fmtPeers, tags, summary, src)
	g.category = Failure
	return g
}

type fmtCase struct{ name, summary, src string }

func peerFmtScenarios() []gen {
	return withoutDuplicates(concat(gofumptRegressions(), gofmtRegressions(), simplifyRegressions(), importsRegressions(), golinesRegressions()))
}

func gofumptRegressions() []gen {
	var out []gen
	for _, c := range []fmtCase{
		{"iota-join", "two lone const declarations that restart iota are not joined into one group (gofumpt 364)", "package m\n\nconst a = iota\nconst b = iota\n"},
		{"iota-join-typed", "two lone typed iota constants keep their values", "package m\n\ntype K int\n\nconst a K = iota\nconst b K = iota\n"},
		{"iota-join-expr", "two lone constants with an iota expression keep their values", "package m\n\nconst a = 1 << iota\nconst b = 1 << iota\n"},
		{"const-join-plain", "two lone constants without iota are grouped", "package m\n\nconst a = 1\nconst b = 2\n"},
		{"const-three-lone", "three adjacent lone constants", "package m\n\nconst a = 1\nconst b = 2\nconst c = 3\n"},
		{"const-group-then-lone", "a const group followed by a lone const", "package m\n\nconst (\n→a = 1\n)\nconst b = 2\n"},
		{"type-comments-join", "joined type declarations with trailing comments stay aligned in one pass (gofumpt 365)", "package m\n\ntype Tintptr *int // assignable to *int\ntype Tint int     // *Tint implements Tinter, interface{}\n"},
		{"var-comments-join", "joined var declarations with trailing comments stay aligned (gofumpt 365)", "package m\n\nvar Tintptr *int // assignable to *int\nvar Tint int     // *Tint implements Tinter, interface{}\n"},
		{"const-comments-join", "joined const declarations with trailing comments stay aligned (gofumpt 365)", "package m\n\nconst Aaa = 1 // one\nconst B = 22 // two\n"},
		{"type-comments-joined", "the output of the joined type declarations is stable (gofumpt 365)", "package m\n\ntype (\n→Tintptr *int // assignable to *int\n→Tint    int  // *Tint implements Tinter, interface{}\n)\n"},
		{"var-adjacent-multiline", "adjacent var declarations around a multi-line value (gofumpt 357)", "package m\n\nvar msgTypes = make([]int, 6)\nvar goTypes = []interface{}{\n→(*int)(nil),\n}\nvar depIdxs = []int32{\n→6,\n}\n"},
		{"var-adjacent-multiline-stable", "the first-pass output of adjacent multi-line vars is a fixed point (gofumpt 357)", "package m\n\nvar (\n→msgTypes = make([]int, 6)\n→goTypes  = []interface{}{\n→→(*int)(nil),\n→}\n)\n\nvar depIdxs = []int32{\n→6,\n}\n"},
		{"var-proto-layout", "a protoc-gen-go style tail of adjacent vars (gofumpt 345)", "package m\n\nvar file_a_proto_goTypes = []any{\n→(*int)(nil), // 0: a.B\n→(*string)(nil), // 1: a.C\n}\nvar file_a_proto_depIdxs = []int32{\n→1, // 0: a.B.c:type_name -> a.C\n→1, // [1:1] is the sub-list for method output_type\n}\n"},
		{"var-single-then-group", "a lone var followed by a one-spec group (gofumpt 355)", "package m\n\nvar X = 1\nvar (\n→Y = 2\n)\n"},
		{"var-single-then-group-stable", "a lone var followed by a lone var settles in one pass (gofumpt 355)", "package m\n\nvar X = 1\nvar Y = 2\n"},
		{"var-group-then-lone", "a var group followed by a lone var", "package m\n\nvar (\n→X = 1\n)\nvar Y = 2\n"},
		{"var-lone-types", "adjacent lone vars with and without types", "package m\n\nvar A int\nvar B = 2\nvar C, D string\n"},
		{"var-lone-comment-between", "adjacent lone vars with a doc comment on the second", "package m\n\nvar A = 1\n\n// B is two.\nvar B = 2\n"},
		{"var-lone-blank-between", "lone vars separated by a blank line are not joined", "package m\n\nvar A = 1\n\nvar B = 2\n"},
		{"var-lone-func-between", "lone vars on both sides of a function", "package m\n\nvar A = 1\n\nfunc F() {}\n\nvar B = 2\nvar C = 3\n"},
		{"struct-paren-method", "parentheses around a struct literal in an if header stay (gofumpt 356)", "package m\n\ntype s struct{}\n\nfunc (s) Foo() int { return 0 }\n\nfunc fn() {\n→if 1 == (s{}.Foo()) {\n→}\n}\n"},
		{"struct-paren-for", "parentheses around a struct literal in a for header stay", "package m\n\ntype s struct{ n int }\n\nfunc fn() {\n→for i := 0; i < (s{3}).n; i++ {\n→}\n}\n"},
		{"struct-paren-switch", "parentheses around a struct literal in a switch tag stay", "package m\n\ntype s struct{ n int }\n\nfunc fn() {\n→switch (s{3}).n {\n→}\n}\n"},
		{"struct-paren-range", "parentheses around a composite literal in a range header stay", "package m\n\nfunc fn() {\n→for range ([]int{1}) {\n→}\n}\n"},
		{"struct-paren-needed", "parentheses that a struct literal in an if header needs", "package m\n\ntype s struct{ ok bool }\n\nfunc fn() {\n→if (s{true}).ok {\n→}\n}\n"},
		{"tag-escaped-json", "backslashes inside a struct tag with JSON are kept (gofumpt 353)", "package m\n\ntype Example struct {\n→Data string §some_tag:\"key:value;default:'{\\\"foo\\\":\\\"bar\\\"}'\"§\n}\n"},
		{"tag-repeated-keys", "a struct tag that repeats a key keeps every value (gofumpt 312)", "package m\n\ntype CLI struct {\n→Level string §short:\"L\" long:\"level\" choice:\"info\" choice:\"warn\" choice:\"error\"§\n}\n"},
		{"tag-single-quote-value", "a struct tag with a quote inside the value", "package m\n\ntype T struct {\n→A string §json:\"a\" db:\"default:'x y'\"§\n}\n"},
		{"tag-backslash-raw", "a struct tag with an escaped backslash", "package m\n\ntype T struct {\n→A string §pattern:\"a\\\\.b\"§\n}\n"},
		{"time-date-zeros", "a call with zero-padded decimal arguments is not turned into octal (gofumpt 335)", "package m\n\nimport \"time\"\n\nvar ts = time.Date(2024, 01, 01, 06, 00, 00, 0, time.UTC)\n"},
		{"octal-forms", "legacy octal literal forms", "package m\n\nvar X = []int{0755, 0o755, 00, 0_7, 0644 | 0111}\n"},
		{"octal-not-octal", "numbers that look octal but are not", "package m\n\nvar X = []any{08.5, 09i, 0, 0x7, 0b1, 0e0, 00.5}\n"},
		{"octal-filemode", "an octal file mode as an argument", "package m\n\nimport \"os\"\n\nfunc F() error { return os.WriteFile(\"x\", nil, 0644) }\n"},
		{"directive-suffix-forms", "directive-like comments with several suffix shapes (gofumpt 331)", "package m\n\n//foo:bar_one\n//foo:bar-two\n//foo:bar01\n//foo:barOne\n//foo:barTwo\nvar X = 1\n"},
		{"directive-spacing", "comments that look like directives or lack a space", "package m\n\n//go:generate echo\n//nolint:all\n//lint:ignore X reason\n//export Foo\n//comment\n//!bang\n//-dash\n//  indented\nvar X = 1\n"},
		{"directive-space-after-slashes", "a go directive written with a space is a plain comment", "package m\n\n// go:generate echo\n//go:noinline\nfunc F() {}\n"},
		{"comment-before-blank", "a blank line before a comment inside a block stays (gofumpt 300)", "package m\n\nfunc F() {\n→x()\n\n→// note\n→y()\n}\n\nfunc x() {}\nfunc y() {}\n"},
		{"comment-after-lone-stmt", "a blank line around a lone comment in a block", "package m\n\nfunc F() {\n\n→// only a comment\n\n}\n"},
		{"import-comment", "an import comment after the package name (gofumpt 289)", "package m // import \"example.com/m\"\n\nvar X = 1\n"},
		{"import-comment-block", "an import comment with a doc comment above", "// Package m is a fixture.\npackage m // import \"example.com/m\"\n"},
		{"generated-file", "a generated file is formatted like any other", "// Code generated by gen. DO NOT EDIT.\n\npackage m\n\nvar A = 1\nvar B = 2\n"},
		{"assign-newline", "a line break after := (gofumpt 354)", "package m\n\nfunc F() {\n→foo :=\n→→\"bar\"\n→_ = foo\n}\n"},
		{"assign-newline-concat", "a line break after := before a concatenation (gofumpt 354)", "package m\n\nfunc F() {\n→long :=\n→→\"aaaaaaaaaaaaaaaaaaaaaaaaa\" +\n→→\"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\"\n→_ = long\n}\n"},
		{"assign-newline-plain", "a line break after = in an assignment", "package m\n\nvar x int\n\nfunc F() {\n→x =\n→→1\n}\n"},
		{"multi-assign-newline", "a line break after a multi-value assignment", "package m\n\nfunc F() {\n→a, b :=\n→→1, 2\n→_, _ = a, b\n}\n"},
		{"multiline-signature", "a signature that breaks before the closing parenthesis", "package m\n\nfunc F(a int,\n→b string) (int, error) {\n→return 0, nil\n}\n"},
		{"multiline-signature-closer", "a signature with its closing parenthesis on the last parameter line", "package m\n\nfunc F(\n→a int,\n→b string) error {\n→return nil\n}\n"},
		{"empty-around-body", "empty lines at the start and end of a function body", "package m\n\nfunc F() {\n\n→println()\n\n}\n"},
		{"empty-before-err-check", "an empty line before a simple error check", "package m\n\nfunc g() error { return nil }\n\nfunc F() error {\n→err := g()\n\n→if err != nil {\n→→return err\n→}\n→return nil\n}\n"},
		{"empty-before-err-check-two", "an empty line before an error check that follows two statements", "package m\n\nfunc g() (int, error) { return 0, nil }\n\nfunc F() error {\n→a, err := g()\n→_ = a\n\n→if err != nil {\n→→return err\n→}\n→return nil\n}\n"},
		{"std-imports-late", "a standard import in the second group", "package m\n\nimport (\n→\"example.com/m/b\"\n\n→\"fmt\"\n)\n\nvar _ = fmt.Sprint(b.X)\n"},
		{"std-imports-mixed-group", "standard and module imports in one group", "package m\n\nimport (\n→\"strings\"\n→\"example.com/m/b\"\n→\"fmt\"\n)\n\nvar _ = fmt.Sprint(strings.ToUpper(b.X))\n"},
		{"std-imports-alias", "an aliased standard import among module imports", "package m\n\nimport (\n→b \"example.com/m/b\"\n→str \"strings\"\n)\n\nvar _ = str.ToUpper(b.X)\n"},
		{"std-imports-dot-blank", "dot and blank standard imports among module imports", "package m\n\nimport (\n→\"example.com/m/b\"\n→_ \"embed\"\n→. \"strings\"\n)\n\nvar _ = ToUpper(b.X)\n"},
		{"std-imports-cgo", "import C next to standard imports", "package m\n\n// #include <stdlib.h>\nimport \"C\"\nimport \"fmt\"\n\nfunc F() { C.free(nil); fmt.Println() }\n"},
		{"single-var-group", "a var group with one spec", "package m\n\nvar (\n→X = 1\n)\n"},
		{"single-const-group", "a const group with one spec", "package m\n\nconst (\n→X = 1\n)\n"},
		{"single-type-group", "a type group with one spec", "package m\n\ntype (\n→X int\n)\n"},
		{"single-const-iota-group", "a const group with one spec that uses iota stays a group or not without changing values", "package m\n\nconst (\n→X = iota\n)\n"},
		{"single-var-group-comment", "a var group with one spec and a comment inside", "package m\n\nvar (\n→// X is one.\n→X = 1\n)\n"},
		{"short-var-decl", "var declarations in a body that can use :=", "package m\n\nfunc F() int {\n→var x = 1\n→var y, z = 2, 3\n→return x + y + z\n}\n"},
		{"short-var-typed", "a typed var in a body stays", "package m\n\nfunc F() int {\n→var x int = 1\n→var y int\n→return x + y\n}\n"},
		{"short-var-func-result", "a var assigned from a call with several results", "package m\n\nfunc g() (int, int) { return 1, 2 }\n\nfunc F() int {\n→var a, b = g()\n→return a + b\n}\n"},
		{"short-var-nil", "a var assigned nil stays", "package m\n\nfunc F() error {\n→var err = error(nil)\n→return err\n}\n"},
		{"short-var-closure", "a var declared in a closure body", "package m\n\nvar F = func() int {\n→var x = 1\n→return x\n}\n"},
		{"composite-newlines-closer", "a composite literal whose closing brace shares a line with the last element", "package m\n\nvar X = []int{1,\n→2}\n"},
		{"composite-newlines-opener", "a composite literal whose first element shares the line with the brace", "package m\n\nvar X = []int{1,\n→2,\n}\n"},
		{"composite-map-mixed", "a map literal with mixed layout", "package m\n\nvar X = map[string]int{\"a\": 1,\n→\"b\": 2}\n"},
		{"comment-after-lbrace", "a comment after the opening brace and an empty line", "package m\n\nfunc F() { // note\n\n→println()\n}\n"},
		{"case-clause-multiline", "a case clause that spans lines", "package m\n\nfunc F(n int) {\n→switch n {\n→case 1,\n→→2: println()\n→}\n}\n"},
		{"case-clause-comment", "a short case clause with a comment", "package m\n\nfunc F(n int) {\n→switch n {\n→case 1: // one\n→→println()\n→}\n}\n"},
		{"generic-multiline", "a generic function with a multi-line type parameter list", "package m\n\nfunc F[\n→K comparable,\n→V any](m map[K]V) int {\n→return len(m)\n}\n"},
		{"adjacent-funcs", "adjacent functions with no blank line", "package m\n\nfunc A() {\n→println()\n}\nfunc B() {\n→println()\n}\n"},
		{"adjacent-types", "adjacent multi-line types with no blank line", "package m\n\ntype A struct {\n→X int\n}\ntype B struct {\n→Y int\n}\n"},
		{"adjacent-type-func", "a multi-line type followed by a function", "package m\n\ntype A struct {\n→X int\n}\nfunc B() {}\n"},
		{"test-file-imports", "a test file with the testing import after module imports", "package m\n\nimport (\n→\"example.com/m/b\"\n→\"testing\"\n)\n\nfunc TestX(t *testing.T) { _ = b.X }\n"},
		{"named-results-grouped", "adjacent parameters of the same type", "package m\n\nfunc F(a int, b int, c string) {}\n"},
		{"raw-string-trailing", "trailing blank lines inside a raw string are kept", "package m\n\nconst S = §a  \n\nb§\n"},
		{"closing-paren-call", "a call with the closing parenthesis on its own line", "package m\n\nimport \"fmt\"\n\nfunc F() {\n→fmt.Println(\"a\",\n→→\"b\",\n→)\n}\n"},
	} {
		extra := []string(nil)
		if strings.Contains(c.src, "example.com/m/b") {
			extra = []string{"b/b.go", "package b\n\n// X is a value.\nconst X = \"x\"\n"}
		}
		g := pf("gofumpt/"+c.name, "gofumpt", "gofumpt", c.summary, c.src, extra...)
		if c.name == "type-comments-join" {
			g.diverge, g.class = "gofumpt=gofumpt-idempotent", "vxfmt=findings gofumpt=findings"
		}
		if strings.HasPrefix(c.name, "test-file") {
			g.files = []string{"go.mod", gomod("example.com/m"), "a_test.go", T(c.src), "b/b.go", "package b\n\n// X is a value.\nconst X = \"x\"\n"}
		}
		out = append(out, g)
	}
	return out
}

func gofmtRegressions() []gen {
	var out []gen
	for _, c := range []fmtCase{
		{"plus-build-only", "a file with only a // +build line keeps its meaning (go 83276)", "// +build go1.9\n\npackage m\n\nvar X = 1\n"},
		{"plus-build-two-lines", "two // +build lines become one go:build expression", "// +build linux\n// +build amd64\n\npackage m\n\nvar X = 1\n"},
		{"plus-build-or", "a // +build line with commas and spaces", "// +build linux,amd64 darwin\n\npackage m\n\nvar X = 1\n"},
		{"plus-build-negated", "a // +build line with a negation", "// +build !windows\n\npackage m\n\nvar X = 1\n"},
		{"plus-build-mismatch", "a go:build line and a // +build line that disagree", "//go:build linux\n// +build darwin\n\npackage m\n\nvar X = 1\n"},
		{"go-build-no-blank", "a go:build line directly above the package clause", "//go:build linux\npackage m\n\nvar X = 1\n"},
		{"go-build-after-license", "a go:build line after a license comment", "// Copyright.\n\n//go:build linux\n\npackage m\n\nvar X = 1\n"},
		{"go-build-spaces", "a go:build expression with irregular spacing", "//go:build   linux&&amd64||darwin\n\npackage m\n\nvar X = 1\n"},
		{"comment-across-comma", "a comment before an argument stays after the comma (go 68190)", "package m\n\nfunc foo(a, b int) {}\n\nfunc F(x, y int) {\n→foo(x, /* name */ y)\n}\n"},
		{"comment-across-comma-literal", "a block comment between elements of a slice literal (go 68190)", "package m\n\nvar X = []int{1, /* two */ 2, 3 /* three */}\n"},
		{"comment-across-comma-params", "a block comment between parameters", "package m\n\nfunc F(a int, /* b */ b int) {}\n"},
		{"comment-unicode-tail", "trailing comments after strings with wide characters (go 73105)", "package m\n\nvar (\n→a = \"é\" // one\n→bb = \"日本語\" // two\n→ccc = \"x\" // three\n)\n"},
		{"comment-unicode-struct", "trailing comments after fields with unicode names", "package m\n\ntype T struct {\n→Ünï int // one\n→B string // two\n}\n"},
		{"dup-imports-blank-line", "a duplicate import separated by an empty line (go 71078)", "package main\n\nimport (\n→\"fmt\"\n\n→\"fmt\"\n)\n\nfunc main() {\n→fmt.Println()\n}\n"},
		{"dup-imports-same-group", "a duplicate import in one group", "package main\n\nimport (\n→\"fmt\"\n→\"fmt\"\n)\n\nfunc main() { fmt.Println() }\n"},
		{"dup-imports-alias", "the same path under two names", "package main\n\nimport (\n→\"fmt\"\n→f \"fmt\"\n)\n\nfunc main() { fmt.Println(); f.Println() }\n"},
		{"func-type-result-index", "a function type with an empty result list followed by a conversion (go 83203)", "package m\n\nvar _ = []func()()(nil)\n"},
		{"func-type-result-conversion", "a function type with a parenthesised result followed by an index (go 83203)", "package m\n\ntype T []int\n\nvar _ = func()(T)[0]\n"},
		{"func-type-result-assert", "a function type result followed by a type assertion (go 83203)", "package m\n\ntype U int\n\nvar _ = func()(U).(U)\n"},
		{"func-type-converted", "a function type converted directly", "package m\n\nvar _ = (func())(nil)\n\nvar _ = (func() int)(nil)\n"},
		{"func-result-parens", "result lists with redundant parentheses", "package m\n\nfunc A() (int)   { return 0 }\nfunc B() (x int) { return }\nfunc C() (int, error) { return 0, nil }\nfunc D() (<-chan int) { return nil }\nfunc E() (func()) { return nil }\n"},
		{"type-param-parens", "a type parameter constraint in parentheses (go 69206)", "package m\n\ntype A[C ((D)),] struct{}\n\ntype D interface{}\n"},
		{"type-param-ptr-ambiguity", "a type parameter list that could be an array length", "package m\n\ntype C interface{}\n\ntype T[P *C,] struct{}\n\ntype U[P interface{ *C }] struct{}\n"},
		{"type-param-comma-only", "a one-element type parameter list with a trailing comma", "package m\n\ntype A[P any,] struct{}\n\nfunc F[T any,](t T) {}\n"},
		{"composite-key-alignment", "values of a map literal align by key length (go 81375)", "package m\n\nvar X = map[string]int{\n→\"a\": 1,\n→\"bbbb\": 2,\n→\"cc\": 3,\n}\n"},
		{"composite-key-alignment-struct", "values of a struct literal align by field name (go 81375)", "package m\n\ntype T struct{ A, Bbbb, Cc int }\n\nvar X = T{\n→A: 1,\n→Bbbb: 2,\n→Cc: 3,\n}\n"},
		{"composite-key-alignment-promoted", "a struct literal that names a promoted field", "package m\n\ntype In struct{ A string }\n\ntype Out struct {\n→In\n→B int\n}\n\nvar X = Out{\n→In: In{A: \"a\"},\n→B: 1,\n}\n"},
		{"composite-key-multiline-value", "a multi-line value breaks the key alignment", "package m\n\nvar X = map[string][]int{\n→\"a\": {1,\n→→2},\n→\"bbbbbbbb\": {3},\n→\"c\": {4},\n}\n"},
		{"composite-key-comments", "keys with trailing comments of different widths", "package m\n\nvar X = map[string]int{\n→\"a\": 1, // one\n→\"bbbb\": 22, // two\n→\"cc\": 333, // three\n}\n"},
		{"composite-key-blank-line", "a blank line splits the key alignment into sections", "package m\n\nvar X = map[string]int{\n→\"a\": 1,\n→\"bbbbbbbb\": 2,\n\n→\"c\": 3,\n→\"dd\": 4,\n}\n"},
		{"composite-key-comment-line", "a comment line splits the alignment", "package m\n\nvar X = map[string]int{\n→\"a\": 1,\n→// between\n→\"bbbbbbbb\": 2,\n}\n"},
		{"comment-chunk-trailing", "trailing comments in chunks separated by a blank line (go 80027)", "package m\n\nvar (\n→a = 1 // one\n→bbbbbb = 2 // two\n\n→c = 3 // three\n→d = 4 // four\n)\n"},
		{"comment-chunk-lines", "trailing comments across lines with no comment (go 80027)", "package m\n\nvar (\n→a = 1 // one\n→bbbbbb = 2\n→c = 3 // three\n)\n"},
		{"comment-chunk-struct", "struct fields with and without comments (go 80027)", "package m\n\ntype T struct {\n→A int // one\n→Bbbbbb string\n→C bool // three\n}\n"},
		{"comment-chunk-multiline-field", "a multi-line field between commented fields", "package m\n\ntype T struct {\n→A int // one\n→B struct {\n→→X int\n→} // two\n→C bool // three\n}\n"},
		{"const-struct-mix", "a const block and a struct that share alignment shapes (go 69843)", "package m\n\nconst (\n→A = 1\n→BBB int = 2\n→C = \"c\" // c\n)\n\ntype T struct {\n→A int §json:\"a\"§\n→BBB string §json:\"b\"§\n}\n"},
		{"const-typed-iota-align", "a const block with types, iota and comments", "package m\n\ntype K int\n\nconst (\n→A K = iota // a\n→Bbbb // b\n→C // c\n)\n"},
		{"const-expr-align", "a const block whose rows have different shapes", "package m\n\nconst (\n→a = 1\n→bbbbbb, c = 2, 3\n→d int = 4\n)\n"},
		{"struct-embedded-align", "struct fields with embedded types and tags", "package m\n\nimport \"io\"\n\ntype T struct {\n→io.Reader §json:\"r\"§\n→*T\n→Name string §json:\"name\"§\n→n int\n}\n"},
		{"struct-tag-align", "struct tags align across fields of different lengths", "package m\n\ntype T struct {\n→A int §json:\"a\"§\n→Bbbbbbbbbb string §json:\"b\"§\n→C []byte\n→D bool §json:\"d\"§\n}\n"},
		{"doc-list", "a doc comment list is rewritten (go doc comments)", "package m\n\n// F does things:\n//  - one\n//  - two\n//\n// Done.\nfunc F() {}\n"},
		{"doc-list-numbered", "a numbered list in a doc comment", "package m\n\n// F does things:\n//\n//  1. first\n//  2. second\nfunc F() {}\n"},
		{"doc-heading", "a heading in a doc comment", "package m\n\n// F is a function.\n//\n// # Heading\n//\n// Text.\nfunc F() {}\n"},
		{"doc-heading-old", "an old-style heading in a doc comment", "package m\n\n// F is a function.\n//\n// Heading\n//\n// Text.\nfunc F() {}\n"},
		{"doc-code-block", "a code block indented with spaces in a doc comment", "package m\n\n// F is a function.\n//\n//     x := 1\n//     _ = x\nfunc F() {}\n"},
		{"doc-code-tab", "a code block indented with a tab in a doc comment", "package m\n\n// F is a function.\n//\n//→x := 1\nfunc F() {}\n"},
		{"doc-directive-move", "a directive in the middle of a doc comment moves to the end", "package m\n\n// F is a function.\n//go:noinline\n// More text.\nfunc F() {}\n"},
		{"doc-directive-only", "a directive alone above a function", "package m\n\n//go:noinline\nfunc F() {}\n"},
		{"doc-link", "a doc link in a comment", "package m\n\n// F calls [G] and [os.Exit].\nfunc F() {}\n\nfunc G() {}\n"},
		{"doc-block-comment", "a block doc comment", "package m\n\n/*\nF is a function.\n  - one\n*/\nfunc F() {}\n"},
		{"doc-on-group", "a doc comment on a const group with directives", "package m\n\n// Constants.\n//\n//lint:ignore X reason\nconst (\n→A = 1\n)\n"},
		{"unary-chains", "unary operators in a row stay separated", "package m\n\nvar a, b, c = 1, 2, true\n\nvar X = []any{- -a, a - -b, a + +b, ^ ^a, ! !c, a- -b}\n"},
		{"unary-chan", "receive operators in a row", "package m\n\nfunc F(c <-chan <-chan int) int { return <- <-c }\n"},
		{"unary-pointer", "address and dereference in a row", "package m\n\nfunc F(p **int) int { return *\t*p + * *p }\n"},
		{"binary-precedence", "spacing follows the precedence depth", "package m\n\nfunc F(a, b, c, d, e int) int {\n→return a+b*c-d/e + a<<b + c&^d | e^a\n}\n"},
		{"binary-index-slice", "spacing inside index and slice expressions", "package m\n\nfunc F(s []int, i, j int) []int {\n→_ = s[i+1]\n→_ = s[i : j+1]\n→_ = s[i+1 : j]\n→_ = s[i+1 : j+1 : 5]\n→return s[:len(s)-1]\n}\n"},
		{"binary-call-args", "spacing in call arguments with operators", "package m\n\nfunc g(a, b int) int { return a }\n\nfunc F(a, b int) int {\n→return g(a+b, a*b) + g(a-b, -a) - g(a / b, a % b)\n}\n"},
		{"binary-long-chain", "a long chain of additions over several lines", "package m\n\nfunc F(a, b, c int) int {\n→return a +\n→→b +\n→→c\n}\n"},
		{"binary-cond-lines", "a boolean condition split over lines", "package m\n\nfunc F(a, b, c bool) bool {\n→return a &&\n→→b ||\n→→c\n}\n"},
		{"else-comments", "comments before else and after the else keyword", "package m\n\nfunc F(b bool) int {\n→if b {\n→→return 1\n→} // one\n→else {\n→→return 2\n→}\n}\n"},
		{"else-if-chain-comments", "a comment between an else-if chain", "package m\n\nfunc F(n int) int {\n→if n == 1 {\n→→return 1\n→} else if n == 2 { // two\n→→return 2\n→} else {\n→→return 3\n→}\n}\n"},
		{"empty-func-comment", "a comment inside an empty function body", "package m\n\nfunc f() { // c\n}\n\nfunc g() {\n→// d\n}\n"},
		{"empty-body-forms", "empty bodies and empty composite types", "package m\n\nfunc f() {\n}\n\nvar _ = struct{}{}\n\nvar _ = func() {\n}\n\ntype T struct {\n}\n\ntype I interface {\n}\n"},
		{"label-indentation", "labels and goto", "package m\n\nfunc F() {\n→goto end\n→end:\n→return\n}\n\nfunc G() {\nL:\n→for {\n→→break L\n→}\n}\n"},
		{"label-empty-stmt", "a label before an empty statement and a stray semicolon", "package m\n\nfunc F() {\nL:\n→;\n→goto L\n}\n"},
		{"select-comments", "comments in select clauses", "package m\n\nfunc F(a, b chan int) {\n→select {\n→// first\n→case <-a:\n→→// got a\n→case b <- 1: // sent\n→default:\n→}\n}\n"},
		{"type-switch-comments", "comments in a type switch", "package m\n\nfunc F(v any) {\n→switch v.(type) { // kinds\n→case int: // int\n→case string:\n→→// string\n→}\n}\n"},
		{"func-literal-args", "function literals as call arguments", "package m\n\nfunc g(f func(), h func()) {}\n\nfunc F() {\n→g(func() {\n→→println()\n→}, func() {\n→→println()\n→})\n}\n"},
		{"string-concat-lines", "a string concatenation over several lines", "package m\n\nvar S = \"a\" +\n→\"b\" +\n→\"c\"\n\nfunc F() string {\n→return \"a\" +\n→→\"b\"\n}\n"},
		{"line-directive-block", "a /*line*/ comment in the middle of a line", "package m\n\nvar X = 1 /*line a.go:10:2*/ + 2\n"},
		{"line-directive-column", "a //line directive with a column", "package m\n\n//line a.go:10:5\nvar X = 1\n"},
		{"generic-instantiation", "explicit instantiation with several type arguments", "package m\n\nfunc F[K comparable, V any](k K, v V) {}\n\nfunc G() {\n→F[string, int](\"a\", 1)\n→_ = F[int, string]\n}\n"},
		{"generic-index-ambiguity", "an index expression that looks like an instantiation", "package m\n\nvar a [][]int\n\nvar X = a[0][1]\n\nfunc F[T any]() {}\n\nvar Y = F[int]\n"},
		{"chan-types-parens", "parentheses in channel types", "package m\n\nvar (\n→a chan (<-chan int)\n→b <-chan (<-chan int)\n→c chan<- (<-chan int)\n→d (<-chan int)\n→e chan (chan<- int)\n)\n"},
		{"array-ellipsis", "array types with ellipsis and constant lengths", "package m\n\nconst N = 3\n\nvar a = [...]int{1, 2}\nvar b [N]int\nvar c [N * 2]int\nvar d = [...]string{2: \"x\", 0: \"y\"}\n"},
		{"ptr-receiver-generic", "methods on generic types", "package m\n\ntype L[T any] struct{}\n\nfunc (l *L[T]) A() {}\nfunc (l L[_]) B() {}\nfunc (L[T]) C() {}\n"},
		{"long-case-list", "a case list over several lines", "package m\n\nfunc F(n int) bool {\n→switch n {\n→case 1,\n→→2,\n→→3:\n→→return true\n→}\n→return false\n}\n"},
		{"dot-chain-lines", "a method chain over several lines", "package m\n\ntype T struct{}\n\nfunc (T) A() T { return T{} }\n\nvar X = T{}.\n→A().\n→A()\n"},
		{"import-grouping-keeps", "import groups and aliases keep their layout", "package m\n\nimport (\n→\"fmt\"\n\n→s \"strings\"\n→_ \"embed\"\n)\n\nvar _ = fmt.Sprint(s.ToUpper(\"\"))\n"},
		{"import-comments", "comments attached to imports", "package m\n\nimport (\n→// fmt prints.\n→\"fmt\" // trailing\n\n→\"os\" // exit\n)\n\nvar _, _ = fmt.Sprint, os.Exit\n"},
		{"import-single-line", "imports on one line with a semicolon", "package m\n\nimport (\"fmt\"; \"os\")\n\nvar _, _ = fmt.Sprint, os.Exit\n"},
		{"import-unsorted-comments", "unsorted imports with comments between", "package m\n\nimport (\n→\"os\"\n→// fmt prints.\n→\"fmt\"\n)\n\nvar _, _ = fmt.Sprint, os.Exit\n"},
		{"semicolons-inline", "several statements on one line", "package m\n\nfunc F() { a := 1; b := 2; _, _ = a, b }\n"},
		{"rune-and-string-escapes", "escape sequences stay as written", "package m\n\nvar X = []any{'\\x41', '\\u0041', \"\\U00000041\", \"\\101\", '\\''}\n"},
		{"number-literals", "number literals keep their spelling", "package m\n\nvar X = []any{0XFF, 0B11, 0O7, 1E3, 0x1P-2, 1_0.0_1, 0x_1}\n"},
		{"var-decl-alignment", "a var block that mixes typed and untyped specs", "package m\n\nvar (\n→a int = 1\n→bbbb = 2\n→c, d string\n)\n"},
		{"interface-method-align", "interface methods with comments", "package m\n\ntype I interface {\n→A() // a\n→Bbbbbb(int) error // b\n→io\n}\n\ntype io interface{}\n"},
		{"func-param-comments", "comments between parameters", "package m\n\nfunc F(\n→a int, // first\n→b int, // second\n) {\n}\n"},
		{"return-multiline", "a return with values over several lines", "package m\n\nfunc F() (int, error) {\n→return 1,\n→→nil\n}\n"},
		{"deep-parens", "redundant nested parentheses", "package m\n\nvar X = (((1)))\n\nvar Y = ((1 + 2)) * ((3))\n"},
		{"call-spread", "a variadic spread call", "package m\n\nfunc g(a ...int) {}\n\nfunc F(s []int) { g(s...); g( s ... ) }\n"},
		{"tabs-and-spaces-in-code", "spaces used as indentation inside nested blocks", "package m\n\nfunc F(b bool) {\n    if b {\n        for {\n            break\n        }\n    }\n}\n"},
		{"mixed-line-endings", "a file with CRLF and LF lines mixed", "package m\r\n\r\nvar X = 1\n\nvar Y = 2\r\n"},
		{"lone-cr", "a lone carriage return between declarations", "package m\n\nvar X = 1\r\rvar Y = 2\n"},
		{"trailing-spaces-comment", "trailing spaces after a line comment", "package m\n\n// note   \nvar X = 1   \n"},
		{"form-feed", "a form feed between declarations", "package m\n\nvar X = 1\f\nvar Y = 2\n"},
	} {
		extra := []string(nil)
		g := pf("gofmt/"+c.name, fmtPeers, "gofmt", c.summary, c.src, extra...)
		out = append(out, g)
	}
	for _, c := range []fmtCase{
		{"missing-comma", "a missing trailing comma in a multi-line call", "package m\n\nfunc g(a, b int) {}\n\nfunc F() {\n→g(1,\n→→2\n→)\n}\n"},
		{"else-newline", "else on a new line", "package m\n\nfunc F(b bool) {\n→if b {\n→}\n→else {\n→}\n}\n"},
		{"brace-newline", "an opening brace on its own line", "package m\n\nfunc F()\n{\n}\n"},
		{"stray-else", "an else without if", "package m\n\nfunc F() {\n→else {\n→}\n}\n"},
		{"goto-no-label", "a goto without a label (go 70957)", "package m\n\nfunc F() {\n→goto\n}\n"},
		{"type-param-method", "a method with its own type parameters", "package m\n\ntype T struct{}\n\nfunc (T) M[P any]() {}\n"},
		{"bad-char", "an illegal character", "package m\n\nvar X = 1 # 2\n"},
		{"bad-number", "a malformed number", "package m\n\nvar X = 0x\n"},
		{"bad-rune", "an empty rune literal", "package m\n\nvar X = ''\n"},
		{"bad-utf8", "invalid UTF-8 inside a string", "package m\n\nvar X = \"\xff\"\n"},
		{"bom-middle", "a byte order mark in the middle of the file", "package m\n\nvar X = 1\n\ufeffvar Y = 2\n"},
		{"deep-nesting-exceeded", "nesting deeper than the parser allows (go 69138)", "package m\n\nvar X = " + strings.Repeat("[", 10050) + strings.Repeat("]", 10050) + "int{}\n"},
	} {
		g := pfFail("gofmt/invalid-"+c.name, "gofmt invalid", c.summary+" is rejected", c.src)
		if c.name == "type-param-method" {
			g.category = Edge
		}
		out = append(out, g)
	}
	return out
}

func simplifyRegressions() []gen {
	var out []gen
	for _, c := range []fmtCase{
		{"range-blank-key", "for _ = range and for _, _ = range", "package m\n\nfunc F(s []int) {\n→for _ = range s {\n→}\n→for _, _ = range s {\n→}\n}\n"},
		{"range-assign", "a range that assigns to existing variables", "package m\n\nfunc F(s []int) (k int) {\n→for k, _ = range s {\n→}\n→return\n}\n"},
		{"slice-len-selector", "a slice up to len of a selector expression", "package m\n\ntype T struct{ s []int }\n\nfunc F(t T) []int { return t.s[1:len(t.s)] }\n"},
		{"slice-len-other", "a slice up to len of another slice", "package m\n\nfunc F(a, b []int) []int { return a[1:len(b)] }\n"},
		{"slice-len-shadowed", "a slice up to a local len that is not the builtin", "package m\n\nfunc F(s []int) []int {\n→len := func([]int) int { return 0 }\n→return s[1:len(s)]\n}\n"},
		{"slice-len-call", "a slice of a call result up to its length", "package m\n\nfunc g() []int { return nil }\n\nfunc F() []int { return g()[1:len(g())] }\n"},
		{"slice-len-three", "a three-index slice up to len", "package m\n\nfunc F(s []int) []int { return s[1:len(s):len(s)] }\n"},
		{"slice-len-string", "a string slice up to len", "package m\n\nfunc F(s string) string { return s[2:len(s)] }\n"},
		{"slice-len-array", "an array slice up to len", "package m\n\nfunc F() []int {\n→var a [3]int\n→return a[1:len(a)]\n}\n"},
		{"literal-nested-slice", "a slice of slices with repeated types", "package m\n\nvar X = [][]int{[]int{1}, []int{2}}\n"},
		{"literal-map-key", "a map with composite keys and values", "package m\n\ntype K struct{ A int }\n\ntype V struct{ B int }\n\nvar X = map[K]V{K{1}: V{2}}\n"},
		{"literal-map-value-pointer", "a map with pointer values", "package m\n\ntype V struct{ B int }\n\nvar X = map[string]*V{\"a\": &V{1}}\n"},
		{"literal-array", "an array of structs with repeated types", "package m\n\ntype P struct{ X int }\n\nvar X = [...]P{P{1}, P{2}}\n"},
		{"literal-interface-elem", "an interface element type that cannot be elided", "package m\n\ntype P struct{ X int }\n\nvar X = []any{P{1}}\n"},
		{"literal-generic", "a generic element type", "package m\n\ntype G[T any] struct{ V T }\n\nvar X = []G[int]{G[int]{1}}\n"},
		{"literal-paren", "a parenthesised composite element", "package m\n\ntype P struct{ X int }\n\nvar X = []P{(P{1})}\n"},
		{"literal-mixed", "elements that already elide and elements that do not", "package m\n\ntype P struct{ X int }\n\nvar X = []P{{1}, P{2}}\n"},
		{"literal-struct-field", "a struct field of a slice type", "package m\n\ntype P struct{ X int }\n\ntype S struct{ L []P }\n\nvar X = S{L: []P{P{1}}}\n"},
		{"literal-pointer-nested", "a slice of pointers to nested composites", "package m\n\ntype P struct{ X int }\n\nvar X = [][]*P{[]*P{&P{1}}}\n"},
		{"literal-empty", "empty composite elements", "package m\n\ntype P struct{}\n\nvar X = []P{P{}, P{}}\n"},
	} {
		out = append(out, pf("gofmt-s/"+c.name, "gofmt-s", "simplify", c.summary, c.src))
	}
	return out
}

func importsRegressions() []gen {
	var out []gen
	b := []string{"b/b.go", "package b\n\n// X is a value.\nconst X = \"x\"\n"}
	for _, c := range []fmtCase{
		{"unused-renamed", "an unused renamed import is removed", "package m\n\nimport str \"strings\"\n\nfunc F() {}\n"},
		{"unused-keeps-blank-dot", "unused blank and dot imports", "package m\n\nimport (\n→_ \"embed\"\n→. \"strings\"\n)\n\nfunc F() {}\n"},
		{"used-only-in-comment", "an import named only in a comment is unused", "package m\n\nimport \"strings\"\n\n// F uses strings.ToUpper in prose.\nfunc F() {}\n"},
		{"shadowed-by-local", "an import shadowed by a local variable is unused", "package m\n\nimport \"strings\"\n\nfunc F() int {\n→strings := []int{1}\n→return len(strings)\n}\n"},
		{"shadowed-param", "an import shadowed by a parameter", "package m\n\nimport \"os\"\n\nfunc F(os int) int { return os }\n"},
		{"all-unused", "every import unused removes the declaration", "package m\n\nimport (\n→\"fmt\"\n→\"os\"\n)\n\nfunc F() {}\n"},
		{"unused-with-comment", "an unused import with a doc comment", "package m\n\nimport (\n→// fmt prints.\n→\"fmt\"\n→\"os\"\n)\n\nvar _ = os.Exit\n"},
		{"unused-in-group", "an unused import in the middle of a group", "package m\n\nimport (\n→\"bytes\"\n→\"fmt\"\n→\"os\"\n)\n\nvar _, _ = bytes.NewBuffer, os.Exit\n"},
		{"missing-unicode", "a missing unicode import", "package m\n\nfunc F(r rune) bool { return unicode.IsUpper(r) }\n"},
		{"missing-nested", "a missing nested standard import", "package m\n\nfunc F() int { return utf8.RuneLen('x') }\n"},
		{"missing-net-http", "a missing net/http import", "package m\n\nfunc F() { _, _ = http.Get(\"x\") }\n"},
		{"missing-filepath", "a missing path/filepath import", "package m\n\nfunc F() string { return filepath.Join(\"a\", \"b\") }\n"},
		{"missing-json", "a missing encoding/json import", "package m\n\nfunc F() ([]byte, error) { return json.Marshal(1) }\n"},
		{"missing-slices", "a missing slices import", "package m\n\nfunc F(s []int) { slices.Sort(s) }\n"},
		{"missing-atomic", "a missing sync/atomic import", "package m\n\nfunc F(p *int32) { atomic.AddInt32(p, 1) }\n"},
		{"missing-template", "a name that text/template and html/template both export", "package m\n\nfunc F() { _ = template.New(\"x\") }\n"},
		{"missing-slog", "a missing log/slog import", "package m\n\nfunc F() { slog.Info(\"x\") }\n"},
		{"missing-cmp", "a missing cmp import", "package m\n\nfunc F(a, b int) int { return cmp.Compare(a, b) }\n"},
		{"missing-rand-v2", "a name that math/rand and math/rand/v2 both export", "package m\n\nfunc F() int { return rand.IntN(3) }\n"},
		{"missing-unknown", "a missing package that does not exist", "package m\n\nfunc F() { nosuchpkg.Do() }\n"},
		{"missing-in-group", "a missing import added to an existing group", "package m\n\nimport (\n→\"os\"\n)\n\nfunc F() { fmt.Println(); os.Exit(1) }\n"},
		{"missing-after-third-party", "a missing import next to a local import", "package m\n\nimport \"example.com/m/b\"\n\nfunc F() { fmt.Println(b.X) }\n"},
		{"cgo-keeps-c", "import C stays with its preamble", "package m\n\n// #include <stdlib.h>\nimport \"C\"\n\nfunc F() { C.free(nil) }\n"},
		{"cgo-and-missing", "import C and a missing import", "package m\n\n// #include <stdlib.h>\nimport \"C\"\n\nfunc F() { C.free(nil); fmt.Println() }\n"},
		{"embed-blank-kept", "a blank embed import with the directive", "package m\n\nimport _ \"embed\"\n\n//go:embed a.go\nvar s string\n"},
		{"sort-by-path-alias", "imports sort by path and not by alias", "package m\n\nimport (\n→z \"strings\"\n→\"fmt\"\n→a \"os\"\n)\n\nvar _, _, _ = z.ToUpper, fmt.Sprint, a.Exit\n"},
		{"sort-groups-keep", "sorting stays inside each group", "package m\n\nimport (\n→\"os\"\n→\"fmt\"\n\n→\"strings\"\n→\"bytes\"\n)\n\nvar _, _, _, _ = os.Exit, fmt.Sprint, strings.ToUpper, bytes.NewBuffer\n"},
		{"sort-versions", "versioned import paths", "package m\n\nimport (\n→\"math/rand/v2\"\n→\"math/rand\"\n)\n\nvar _, _ = rand.IntN, rand.Intn\n"},
		{"merge-singles", "three single import declarations", "package m\n\nimport \"os\"\nimport \"fmt\"\nimport \"bytes\"\n\nvar _, _, _ = os.Exit, fmt.Sprint, bytes.NewBuffer\n"},
		{"import-line-comment-first", "a comment above the import block", "package m\n\n// imports below\nimport (\n→\"os\"\n)\n\nvar _ = os.Exit\n"},
		{"local-package-name-differs", "a local package whose name differs from its folder", "package m\n\nvar _ = bee.X\n"},
		{"local-used-unaliased", "a local import used under its package name", "package m\n\nimport \"example.com/m/bee\"\n\nvar _ = bee.X\n"},
		{"local-unused", "an unused local import", "package m\n\nimport \"example.com/m/b\"\n\nfunc F() {}\n"},
		{"test-file-missing", "a test file missing the testing import", "package m\n\nfunc TestX(t *testing.T) {}\n"},
	} {
		extra := b
		if strings.HasPrefix(c.name, "local-package-name-differs") || c.name == "local-used-unaliased" {
			extra = []string{"bee/bee.go", "package bee\n\n// X is a value.\nconst X = \"x\"\n"}
		}
		g := pf("goimports/"+c.name, "goimports", "goimports", c.summary, c.src, extra...)
		if c.name == "test-file-missing" {
			g.files = []string{"go.mod", gomod("example.com/m"), "a_test.go", T(c.src)}
		}
		out = append(out, g)
	}
	return out
}

func golinesRegressions() []gen {
	long := "\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\""
	var out []gen
	for _, c := range []fmtCase{
		{"tag-escaped-quotes", "a long struct tag with escaped quotes is not rewritten (golines 161)", "package m\n\ntype T struct {\n→Field []string §default:\"[\\\"a\\\"]\" json:\"field_name_that_is_long\" yaml:\"field_name_that_is_long\" validate:\"required\"§\n}\n"},
		{"raw-backslashes", "a raw string with backslashes keeps them (golines 142)", "package m\n\nvar Re = §^\\d+\\.\\d+$§ + \"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\"\n"},
		{"tag-newline-escape", "a struct tag that holds a newline escape (golines 134)", "package m\n\ntype T struct {\n→A string §json:\"a\" help:\"line one\\nline two aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\"§\n}\n"},
		{"index-in-decl", "a long index expression in a declaration (golines 128)", "package m\n\nvar m = map[string]map[string]string{}\n\nvar V = m[\"aaaaaaaaaaaaaaaaaaaa\"][\"bbbbbbbbbbbbbbbbbbbbbbbb\"] + m[\"cccccccccccccccccccccccccc\"][\"dddddddddddddddddddddddddd\"]\n"},
		{"interface-in-struct", "a long method inside an interface field (golines 126)", "package m\n\ntype T struct {\n→I interface {\n→→Long(aaaaaaaaaaaaaaaaaaaa int, bbbbbbbbbbbbbbbbbbbbbbbb string, cccccccccccccccccccccccccc float64)\n→}\n}\n"},
		{"if-init-statement", "a long if statement with an init (golines 139)", "package m\n\nfunc g(a, b, c, d string) error { return nil }\n\nfunc F() {\n→if err := g(" + long + "); err != nil {\n→→return\n→}\n}\n"},
		{"literal-already-broken", "a struct literal that already has line breaks (golines 131)", "package m\n\ntype T struct{ A, B string }\n\nvar X = T{\n→A: \"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\", B: \"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\",\n}\n"},
		{"short-line-untouched", "a function that fits is untouched (golines 123)", "package m\n\nfunc g(a, b string) string { return a + b }\n\nvar X = g(\"a\", \"b\")\n"},
		{"plus-concat", "a long concatenation with plus (golines 168)", "package m\n\nvar X = \"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\" + \"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\" + \"ccccccccccccccccccccccccccc\"\n"},
		{"short-chain", "a short chain stays on one line (golines 164)", "package m\n\ntype T struct{}\n\nfunc (T) A() T { return T{} }\n\nvar X = T{}.A().A().A()\n"},
		{"comment-line-long", "a long comment is left alone (golines 125)", "package m\n\n// aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb cccc\nfunc F() {}\n"},
		{"case-list-long", "a long case list (golines 159)", "package m\n\nfunc F(s string) bool {\n→switch s {\n→case \"aaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccc\", \"dddddddddddddddddddddd\", \"eeeeeeeeeeeeeeeeeeee\":\n→→return true\n→}\n→return false\n}\n"},
		{"slice-literal-block", "a long slice literal inside a function (golines 178)", "package m\n\nfunc F() []string {\n→return []string{" + long + ", \"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee\"}\n}\n"},
		{"gorm-comment-tag", "a long struct tag line with a trailing comment (golines 153)", "package m\n\ntype T struct {\n→ID uint §gorm:\"primaryKey;column:id;type:bigint;not null;autoIncrement:true\"§ // primary key of the row\n}\n"},
		{"tab-indent-width", "the tab width counts toward the limit", "package m\n\nfunc g(a, b, c string) {}\n\nfunc F() {\n→if true {\n→→if true {\n→→→g(\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\", \"ccccccccccccccccccc\")\n→→}\n→}\n}\n"},
		{"unicode-width", "a line of wide characters near the limit", "package m\n\nvar X = []string{\"日本語日本語日本語日本語日本語\", \"日本語日本語日本語日本語日本語\", \"日本語日本語日本語日本語日本語\", \"日本語日本語\"}\n"},
		{"multiline-string-arg", "a long call with a raw string argument", "package m\n\nfunc g(a, b string) {}\n\nfunc F() {\n→g(§line one\nline two§, \"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\")\n}\n"},
		{"generic-decl-long", "a long generic function declaration", "package m\n\nfunc Long[Taaaaaaaaaaaaaaaaaaaa any, Tbbbbbbbbbbbbbbbbbbbbbbbb comparable](aaaaaaaaaaaaaaaaaaaa Taaaaaaaaaaaaaaaaaaaa, bbbbbbbbbbbbbbbbbbbbbbbb Tbbbbbbbbbbbbbbbbbbbbbbbb) {}\n"},
	} {
		g := lf("peers/golines/"+c.name, Edge, c.summary, T(c.src))
		g.tags += " peers"
		out = append(out, g)
	}
	return out
}
