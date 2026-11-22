package conformance

import "strings"

const (
	fmtPeers         = "gofmt gofmt-s gofumpt goimports"
	fmtPeersEmbedded = fmtPeers + " goimports-embedded"
)

func vf(name, category, tags, summary, src string, extra ...string) gen {
	peers := fmtPeersEmbedded
	if strings.HasPrefix(name, "invalid/") {
		peers = fmtPeers
	}
	return gen{name: name, tool: "vxfmt", peers: peers, category: category, tags: "vxfmt " + tags, summary: summary,
		files: append([]string{"go.mod", gomod("example.com/m"), "a.go", src}, extra...)}
}

var idioms = []struct{ name, summary, src string }{
	{"hello", "a function call", "package m\n\nimport \"fmt\"\n\nfunc Hello(name string) {\n\tfmt.Println(\"hello\", name)\n}\n"},
	{"struct-tags", "a struct with aligned tags", "package m\n\ntype User struct {\n\tID    int    `json:\"id\"`\n\tName  string `json:\"name\"`\n\tEmail string `json:\"email,omitempty\"`\n}\n"},
	{"iota", "a const block with iota", "package m\n\ntype Color int\n\nconst (\n\tRed Color = iota\n\tGreen\n\tBlue\n)\n"},
	{"var-block", "an aligned var block", "package m\n\nvar (\n\ta    = 1\n\tbb   = \"two\"\n\tcccc = 3.0\n)\n"},
	{"interface", "an interface", "package m\n\ntype Store interface {\n\tGet(key string) (string, error)\n\tPut(key, value string) error\n}\n"},
	{"generic-func", "a generic function", "package m\n\nfunc Map[T, U any](s []T, f func(T) U) []U {\n\tout := make([]U, 0, len(s))\n\tfor _, v := range s {\n\t\tout = append(out, f(v))\n\t}\n\treturn out\n}\n"},
	{"constraint-union", "a constraint with a union", "package m\n\ntype Number interface {\n\t~int | ~int64 | ~float64\n}\n\nfunc Sum[T Number](s ...T) T {\n\tvar t T\n\tfor _, v := range s {\n\t\tt += v\n\t}\n\treturn t\n}\n"},
	{"generic-type", "a generic type with a method", "package m\n\ntype Stack[T any] struct {\n\titems []T\n}\n\nfunc (s *Stack[T]) Push(v T) {\n\ts.items = append(s.items, v)\n}\n"},
	{"closure", "a closure that captures a variable", "package m\n\nfunc Counter() func() int {\n\tn := 0\n\treturn func() int {\n\t\tn++\n\t\treturn n\n\t}\n}\n"},
	{"switch", "a switch with fallthrough", "package m\n\nfunc Kind(n int) string {\n\tswitch {\n\tcase n < 0:\n\t\treturn \"neg\"\n\tcase n == 0:\n\t\tfallthrough\n\tdefault:\n\t\treturn \"other\"\n\t}\n}\n"},
	{"type-switch", "a type switch", "package m\n\nfunc Name(v any) string {\n\tswitch x := v.(type) {\n\tcase int:\n\t\t_ = x\n\t\treturn \"int\"\n\tcase string, []byte:\n\t\treturn \"text\"\n\t}\n\treturn \"\"\n}\n"},
	{"select", "a select statement", "package m\n\nfunc Wait(a, b chan int, done <-chan struct{}) int {\n\tselect {\n\tcase v := <-a:\n\t\treturn v\n\tcase b <- 1:\n\t\treturn 0\n\tcase <-done:\n\t\treturn -1\n\t}\n}\n"},
	{"labels", "labelled break, continue and goto", "package m\n\nfunc Find(m [][]int, x int) bool {\nouter:\n\tfor _, row := range m {\n\t\tfor _, v := range row {\n\t\t\tif v < 0 {\n\t\t\t\tcontinue outer\n\t\t\t}\n\t\t\tif v == x {\n\t\t\t\tgoto found\n\t\t\t}\n\t\t}\n\t}\n\treturn false\nfound:\n\treturn true\n}\n"},
	{"defer-recover", "defer with recover", "package m\n\nfunc Safe(f func()) (err error) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\terr = nil\n\t\t}\n\t}()\n\tf()\n\treturn nil\n}\n"},
	{"goroutine", "a goroutine and a channel", "package m\n\nfunc Async(f func() int) <-chan int {\n\tc := make(chan int, 1)\n\tgo func() {\n\t\tc <- f()\n\t}()\n\treturn c\n}\n"},
	{"map-literal", "a map literal", "package m\n\nvar Codes = map[string]int{\n\t\"ok\":        200,\n\t\"not found\": 404,\n\t\"teapot\":    418,\n}\n"},
	{"nested-literal", "nested composite literals with elided types", "package m\n\ntype P struct{ X, Y int }\n\nvar Lines = [][]P{\n\t{{1, 2}, {3, 4}},\n\t{{5, 6}},\n}\n"},
	{"three-index", "a three-index slice expression", "package m\n\nfunc Cap(s []int) []int {\n\treturn s[1:2:3]\n}\n"},
	{"multiline-call", "a call with one argument per line", "package m\n\nimport \"fmt\"\n\nfunc Log(a, b, c string) {\n\tfmt.Println(\n\t\ta,\n\t\tb,\n\t\tc,\n\t)\n}\n"},
	{"long-line", "a line longer than any limit stays as is", "package m\n\nfunc Long(aaaaaaaaaaaaaaaaaaaa, bbbbbbbbbbbbbbbbbbbbbbbb, cccccccccccccccccccccccccc, dddddddddddddddddddddddddd, eeeeeeeeeeeeeeeeeeeeee int) int {\n\treturn aaaaaaaaaaaaaaaaaaaa + bbbbbbbbbbbbbbbbbbbbbbbb + cccccccccccccccccccccccccc + dddddddddddddddddddddddddd + eeeeeeeeeeeeeeeeeeeeee\n}\n"},
	{"doc-comments", "doc comments on every kind of declaration", "// Package m is a fixture.\npackage m\n\n// T is a type.\ntype T int\n\n// C is a constant.\nconst C = 1\n\n// F is a function.\nfunc F() {}\n"},
	{"inline-comments", "trailing comments aligned in a block", "package m\n\nconst (\n\tA   = 1   // one\n\tBB  = 22  // two\n\tCCC = 333 // three\n)\n"},
	{"block-comment", "a block comment between declarations", "package m\n\n/*\nThis is a block\ncomment.\n*/\n\nvar X = 1\n"},
	{"comment-in-call", "a comment inside call arguments", "package m\n\nfunc g(a, b int) int { return a + b }\n\nvar X = g(1 /* b */, 2)\n"},
	{"comment-before-else", "a comment before else", "package m\n\nfunc F(b bool) int {\n\tif b {\n\t\treturn 1\n\t} else {\n\t\t// otherwise\n\t\treturn 2\n\t}\n}\n"},
	{"comment-end-of-file", "a comment at the end of the file", "package m\n\nvar X = 1\n\n// end\n"},
	{"comment-in-struct", "comments inside a struct", "package m\n\ntype T struct {\n\t// A is first.\n\tA int\n\n\t// B is second.\n\tB string\n}\n"},
	{"go-generate", "a go:generate directive", "package m\n\n//go:generate stringer -type=Kind\n\ntype Kind int\n"},
	{"go-embed", "a go:embed directive", "package m\n\nimport _ \"embed\"\n\n//go:embed a.go\nvar src string\n"},
	{"go-build", "a go:build line", "//go:build linux && amd64\n\npackage m\n\nvar X = 1\n"},
	{"go-noinline", "a go:noinline directive after a doc comment", "package m\n\n// F is not inlined.\n//\n//go:noinline\nfunc F() int { return 1 }\n"},
	{"line-directive", "a //line directive", "package m\n\n//line gen.y:10\nvar X = 1\n"},
	{"cgo-preamble", "a cgo preamble", "package m\n\n/*\n#include <stdlib.h>\n\nstatic int twice(int x) { return 2 * x; }\n*/\nimport \"C\"\n\nfunc Twice(x int) int { return int(C.twice(C.int(x))) }\n"},
	{"cgo-export", "an //export directive", "package m\n\nimport \"C\"\n\n//export Add\nfunc Add(a, b C.int) C.int { return a + b }\n"},
	{"raw-string", "a multi-line raw string", "package m\n\nconst Q = `SELECT *\n  FROM t\n WHERE x = 1`\n"},
	{"runes", "rune and string escapes", "package m\n\nvar R = []rune{'a', '\\n', '\\x41', '\\u00e9', '\\U0001F600', '\\''}\n\nvar S = \"tab\\tquote\\\"\"\n"},
	{"numbers", "number literal forms", "package m\n\nvar N = []any{0x1F, 0o17, 0b1010, 1_000_000, 1e9, 0x1p-2, 3i, .5}\n"},
	{"embedding", "struct and interface embedding", "package m\n\nimport \"io\"\n\ntype RW interface {\n\tio.Reader\n\tio.Writer\n}\n\ntype S struct {\n\tio.Reader\n\tn int\n}\n"},
	{"anonymous-struct", "an anonymous struct value", "package m\n\nvar Config = struct {\n\tHost string\n\tPort int\n}{\n\tHost: \"localhost\",\n\tPort: 8080,\n}\n"},
	{"func-types", "function types and variadics", "package m\n\ntype Handler func(name string, args ...any) error\n\nfunc Apply(h Handler, xs ...any) error { return h(\"x\", xs...) }\n"},
	{"named-results", "named results", "package m\n\nfunc Div(a, b int) (q, r int, ok bool) {\n\tif b == 0 {\n\t\treturn\n\t}\n\treturn a / b, a % b, true\n}\n"},
	{"if-init", "if with an init statement and else-if chain", "package m\n\nfunc Sign(f func() int) int {\n\tif v := f(); v > 0 {\n\t\treturn 1\n\t} else if v < 0 {\n\t\treturn -1\n\t}\n\treturn 0\n}\n"},
	{"imports-grouped", "std and module imports in groups", "package m\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n\n\t\"example.com/m/b\"\n)\n\nvar _ = fmt.Sprint(strings.ToUpper(b.X))\n"},
	{"import-forms", "dot, blank and alias imports", "package m\n\nimport (\n\t_ \"embed\"\n\tstr \"strings\"\n\t. \"unicode\"\n)\n\nvar _ = str.ToUpper\n\nvar _ = IsUpper\n"},
	{"alias", "type aliases, generic too", "package m\n\ntype ID = int64\n\ntype List[T any] = []T\n"},
	{"one-line-funcs", "one-line function bodies", "package m\n\nfunc Zero() int { return 0 }\n\nfunc Nop() {}\n"},
	{"operators", "spacing by operator precedence", "package m\n\nfunc Calc(a, b, c int) int {\n\treturn a*b + c - a/b<<2 | c&^a\n}\n"},
	{"parens", "parenthesised expressions", "package m\n\nfunc P(a, b int) bool { return (a+b) > (a-b) && !(a == b) }\n"},
	{"arrays", "array lengths and ellipsis", "package m\n\nvar A = [...]string{\"a\", \"b\"}\n\nvar B [2][3]int\n"},
	{"chan-dirs", "channel direction types", "package m\n\nfunc Pipe(in <-chan int, out chan<- int, both chan (<-chan int)) {}\n"},
	{"method-expr", "method values and expressions", "package m\n\ntype T struct{}\n\nfunc (T) M() {}\n\nvar F = T.M\n\nvar G = T{}.M\n"},
	{"builtins", "min, max and clear", "package m\n\nfunc B(m map[string]int, a, b int) int {\n\tclear(m)\n\treturn min(a, b) + max(a, b, 3)\n}\n"},
	{"range-int", "range over an int and over a function", "package m\n\nfunc Each(n int, seq func(func(int) bool)) {\n\tfor i := range n {\n\t\t_ = i\n\t}\n\tfor v := range seq {\n\t\t_ = v\n\t}\n}\n"},
	{"struct-comments-align", "struct fields with trailing comments", "package m\n\ntype T struct {\n\tA    int    // a\n\tBB   string // bb\n\tCCCC bool   // cccc\n}\n"},
}

func mess(src string) string {
	var b strings.Builder
	for _, l := range strings.Split(src, "\n") {
		trimmed := strings.TrimLeft(l, "\t")
		b.WriteString(strings.Repeat("  ", len(l)-len(trimmed)))
		b.WriteString(trimmed)
		if trimmed != "" && !strings.HasPrefix(trimmed, "//") && !strings.HasSuffix(trimmed, "`") {
			b.WriteString("  ")
		}
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func fmtScenarios() []gen {
	var out []gen
	extra := func(name string) []string {
		if name == "imports-grouped" {
			return []string{"b/b.go", "package b\n\n// X is a value.\nconst X = \"x\"\n"}
		}
		return nil
	}
	for _, i := range idioms {
		out = append(out,
			vf("formatted/"+i.name, Success, "formatted", i.summary+", already formatted", i.src, extra(i.name)...),
			vf("messy/"+i.name, Finding, "messy", i.summary+", indented with spaces and with trailing blanks", mess(i.src), extra(i.name)...),
		)
	}
	for _, e := range []struct{ name, src, summary string }{
		{"unbalanced", "package m\n\nfunc X( {\n", "an unbalanced parameter list"},
		{"no-package", "func X() {}\n", "a file without a package clause"},
		{"bad-import", "package m\n\nimport fmt\n", "an import path that is not a string"},
		{"stray-brace", "package m\n\n}\n", "a stray closing brace"},
		{"body", "package m\n\nfunc F() { x := }\n", "a syntax error inside a body"},
		{"unterminated-string", "package m\n\nvar s = \"x\n", "an unterminated string"},
		{"unterminated-comment", "package m\n\n/* never closed\n", "an unterminated block comment"},
		{"import-after-decl", "package m\n\nvar x = 1\n\nimport \"fmt\"\n", "an import after a declaration"},
		{"empty-file", "", "an empty file"},
		{"nul-byte", "package m\n\nvar s = \"\x00\"\n", "a NUL byte in a string"},
	} {
		category, summary := Failure, e.summary+" is rejected"
		if e.name == "empty-file" || e.name == "no-package" {
			category, summary = Edge, e.summary+" is rejected by gofmt and gofumpt; goimports reads it as a fragment"
		}
		out = append(out, vf("invalid/"+e.name, category, "invalid", summary, e.src))
	}
	nfn := vf("edge/no-final-newline", Finding, "edge", "a file without a final newline gets one", "package m\n\nvar X = 1\n")
	nfn.noFinalNewline = "a.go"
	out = append(out, nfn,
		vf("edge/crlf", Finding, "edge crlf", "CRLF line endings become LF", "package m\r\n\r\nvar X = 1\r\n"),
		vf("edge/crlf-raw-string", Finding, "edge crlf", "a carriage return inside a raw string is removed", "package m\n\nconst S = `a\r\nb`\n"),
		vf("edge/bom", Edge, "edge bom", "a byte order mark at the start of the file", "\ufeffpackage m\n\nvar X = 1\n"),
		vf("edge/blank-lines", Finding, "edge", "runs of blank lines collapse to one", "package m\n\n\n\nvar X = 1\n\n\n\nvar Y = 2\n"),
		vf("edge/trailing-blank-lines", Finding, "edge", "blank lines at the end of the file are removed", "package m\n\nvar X = 1\n\n\n"),
		vf("edge/leading-blank-lines", Finding, "edge", "blank lines before the package clause are removed", "\n\n\npackage m\n"),
		vf("edge/empty-decls", Edge, "edge simplify", "empty grouped declarations, which only gofmt without -s keeps", "package m\n\nimport ()\n\nconst ()\n\nvar ()\n\ntype ()\n"),
		vf("edge/tabs-in-comment", Success, "edge", "tabs and spaces inside a comment are kept", "package m\n\n// a\tb  c\nvar X = 1\n"),
		vf("edge/unicode-idents", Success, "edge", "unicode identifiers", "package m\n\nvar café, π = 1, 3.14\n"),
		vf("edge/two-files", Finding, "edge", "two files formatted in one run", "package m\n\nvar  X = 1\n", "b.go", "package m\n\nvar  Y = 2\n"),
	)
	for _, s := range []struct{ name, src, summary string }{
		{"composite-type", "package m\n\nvar X = []struct{ A int }{struct{ A int }{1}}\n", "a repeated composite type that -s elides"},
		{"slice-len", "package m\n\nfunc F(s []int) []int { return s[1:len(s)] }\n", "s[a:len(s)] that -s shortens"},
		{"range-blank", "package m\n\nfunc F(s []int) {\n\tfor _ = range s {\n\t}\n}\n", "for _ = range that -s shortens"},
		{"map-literal-type", "package m\n\nvar M = map[string][]int{\"a\": []int{1}}\n", "a map value type that -s elides"},
		{"pointer-literal", "package m\n\ntype P struct{ X int }\n\nvar S = []*P{&P{1}}\n", "&T{} in a []*T literal that -s elides"},
	} {
		out = append(out, vf("simplify/"+s.name, Edge, "simplify", s.summary, s.src))
	}
	for _, s := range []struct{ name, src, summary string }{
		{"octal", "package m\n\nvar X = 0755\n", "an old octal literal that gofumpt rewrites"},
		{"var-short", "package m\n\nfunc F() int {\n\tvar x = 1\n\treturn x\n}\n", "a simple var declaration in a body"},
		{"empty-line-after-brace", "package m\n\nfunc F() {\n\n\tprintln()\n\n}\n", "empty lines after { and before }"},
		{"std-imports-grouping", "package m\n\nimport (\n\t\"example.com/m/b\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint(b.X)\n", "a std import after a module import"},
		{"comment-space", "package m\n\n//comment without a space\nvar X = 1\n", "a comment without a space after //"},
		{"multiline-params", "package m\n\nfunc F(\n\ta int,\n\tb int) {\n}\n", "a multi-line parameter list closed on the last line"},
		{"composite-newlines", "package m\n\nvar X = []int{\n\n\t1,\n\n}\n", "empty lines inside a composite literal"},
		{"short-case", "package m\n\nfunc F(n int) {\n\tswitch n {\n\tcase 1: println()\n\t}\n}\n", "a case clause on one line"},
	} {
		g := vf("gofumpt/"+s.name, Edge, "gofumpt", s.summary, s.src)
		if strings.Contains(s.src, "example.com/m/b") {
			g.files = append(g.files, "b/b.go", "package b\n\n// X is a value.\nconst X = \"x\"\n")
		}
		out = append(out, g)
	}
	for _, s := range []struct{ name, src, summary string }{
		{"missing-std", "package m\n\nfunc F() string { return strings.ToUpper(\"x\") }\n", "a missing standard import that goimports adds"},
		{"unused", "package m\n\nimport \"strings\"\n\nfunc F() {}\n", "an unused import that goimports removes"},
		{"missing-two", "package m\n\nfunc F() { fmt.Println(strings.ToUpper(\"x\")) }\n", "two missing imports"},
		{"missing-local", "package m\n\nvar _ = b.X\n", "a missing import of a module package"},
		{"ungrouped", "package m\n\nimport \"fmt\"\nimport \"strings\"\n\nvar _ = fmt.Sprint(strings.ToUpper(\"\"))\n", "two single imports"},
		{"unsorted", "package m\n\nimport (\n\t\"strings\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint(strings.ToUpper(\"\"))\n", "unsorted imports"},
		{"rand-ambiguous", "package m\n\nvar _ = rand.Int()\n", "a name that two std packages export"},
		{"renamed", "package m\n\nimport str \"strings\"\n\nvar _ = str.ToUpper\n", "a renamed import that is used"},
	} {
		g := vf("goimports/"+s.name, Edge, "goimports", s.summary, s.src)
		if strings.Contains(s.src, "b.X") {
			g.files = append(g.files, "b/b.go", "package b\n\n// X is a value.\nconst X = \"x\"\n")
		}
		out = append(out, g)
	}
	return append(out, golinesScenarios()...)
}
