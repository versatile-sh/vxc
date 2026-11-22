package conformance

func ps(name, category, tags, summary, src string) gen {
	return gen{name: name, tool: "vxc_parser", peers: "go/parser", category: category, tags: "parser " + tags, summary: summary, files: []string{"a.go", src}}
}

func parserScenarios() []gen {
	var out []gen
	for _, i := range idioms {
		out = append(out,
			ps("valid/"+i.name, Success, "valid", i.summary, i.src),
			ps("spaced/"+i.name, Success, "valid", i.summary+", indented with spaces and with trailing blanks", mess(i.src)),
		)
	}
	for _, e := range []struct{ name, src, summary string }{
		{"unbalanced-params", "package m\n\nfunc X( {\n", "an unbalanced parameter list"},
		{"no-package", "func X() {}\n", "a file without a package clause"},
		{"bad-package-name", "package 1m\n", "a package name that is not an identifier"},
		{"bad-import", "package m\n\nimport fmt\n", "an import path that is not a string"},
		{"stray-brace", "package m\n\n}\n", "a stray closing brace"},
		{"unterminated-string", "package m\n\nvar s = \"x\n", "an unterminated string"},
		{"unterminated-raw", "package m\n\nvar s = `x\n", "an unterminated raw string"},
		{"unterminated-comment", "package m\n\n/* never closed\n", "an unterminated block comment"},
		{"import-after-decl", "package m\n\nvar x = 1\n\nimport \"fmt\"\n", "an import after a declaration"},
		{"empty-file", "", "an empty file"},
		{"bad-type", "package m\n\ntype T struct {\n", "an unterminated struct type"},
		{"bad-generic", "package m\n\nfunc F[T any(x T) {}\n", "an unclosed type parameter list"},
		{"bad-const", "package m\n\nconst = 1\n", "a const without a name"},
		{"bad-var", "package m\n\nvar 1x = 1\n", "a var name that starts with a digit"},
		{"missing-func-name", "package m\n\nfunc () {}\n", "a function without a name"},
		{"bad-rune", "package m\n\nvar r = 'ab'\n", "a rune literal with two characters"},
		{"bad-escape", "package m\n\nvar s = \"\\q\"\n", "an unknown escape sequence"},
		{"bad-number", "package m\n\nvar n = 0x\n", "a hexadecimal literal without digits"},
		{"bad-octal", "package m\n\nvar n = 09\n", "an invalid octal literal"},
		{"stray-token", "package m\n\nvar x = 1 +\n", "an expression cut short at the end of the file"},
		{"double-package", "package m\npackage n\n", "two package clauses"},
		{"keyword-name", "package m\n\nvar func = 1\n", "a keyword used as a name"},
		{"bad-interface", "package m\n\ntype I interface { M( }\n", "an interface method with an unclosed list"},
		{"bad-struct-tag", "package m\n\ntype T struct { A int 1 }\n", "a struct tag that is not a string"},
		{"nul-byte", "package m\n\nvar s = \"\x00\"\n", "a NUL byte"},
		{"bom-middle", "package m\n\nvar s = 1\ufeff\n", "a byte order mark in the middle of the file"},
		{"bad-utf8", "package m\n\nvar s = \"\xff\"\n", "invalid UTF-8 in a string"},
		{"bad-label", "package m\n\nvar x = L:\n", "a label in an expression"},
	} {
		out = append(out, ps("invalid/"+e.name, Failure, "invalid", e.summary+" is rejected by both", e.src))
	}
	for _, e := range []struct{ name, src, summary string }{
		{"body-assign", "package m\n\nfunc F() { x := }\n", "a missing operand in a function body"},
		{"body-keyword", "package m\n\nfunc F() { if }\n", "an if without a condition in a body"},
		{"closure-body", "package m\n\nvar F = func() { return return }\n", "a syntax error in a closure body"},
	} {
		g := ps("lazy-body/"+e.name, Edge, "lazy-body", e.summary+": vxc_parser reads bodies only when asked", e.src)
		g.diverge, g.class = "go/parser=lazy-bodies", "vxc_parser=clean go/parser=error"
		out = append(out, g)
	}
	for _, e := range []struct{ name, src, summary string }{
		{"bom", "\ufeffpackage m\n", "a byte order mark at the start"},
		{"crlf", "package m\r\n\r\n// C is.\r\nvar C = 1\r\n", "CRLF line endings"},
		{"no-final-newline", "package m\n\nvar X = 1", "no final newline"},
		{"line-directive", "package m\n\n//line other.go:100:5\nvar X = 1\n", "a //line directive moves the positions"},
		{"line-directive-block", "package m\n\nvar X = /*line other.go:7:3*/ 1\n", "a /*line*/ directive inside a line"},
		{"go-build-cr", "//go:build\rgo1\npackage m\n", "a carriage return inside a go:build line"},
		{"go-build-version", "//go:build go1.21 && linux\n\npackage m\n", "the Go version of a go:build line"},
		{"go-build-after-doc", "// Doc.\n\n//go:build go1.22\n\npackage m\n", "a go:build line after a comment"},
		{"go-build-late", "package m\n\n//go:build go1.22\n", "a go:build line after the package clause is no constraint"},
		{"only-package", "package m\n", "a file with only a package clause"},
		{"comments-only-after", "package m\n\n// one\n\n/* two */\n", "comments after the last declaration"},
		{"deep-nesting", "package m\n\nvar X = [][][][]int{{{{1}}}}\n", "deeply nested composite literals"},
		{"long-literal", "package m\n\nvar S = \"" + longString + "\"\n", "a long string literal"},
		{"semicolons", "package m; var A = 1; var B = 2\n", "explicit semicolons on one line"},
		{"unicode-idents", "package m\n\nvar café, π = 1, 3.14\n", "unicode identifiers"},
		{"generic-method-recv", "package m\n\ntype P[K comparable, V any] struct{}\n\nfunc (p *P[K, V]) Get(k K) (v V) { return }\n", "a method on a type with two type parameters"},
		{"array-or-generic", "package m\n\nconst N = 2\n\ntype A [N]int\n\ntype G[T any] []T\n", "an array length and a type parameter list that look alike"},
		{"func-type-params", "package m\n\nvar F func(int, ...string) (bool, error)\n", "a function type with variadic and multiple results"},
		{"interface-union", "package m\n\ntype C interface {\n\t~int | ~string\n\tcomparable\n}\n", "an interface with a union and an embedded constraint"},
		{"struct-embedded-generic", "package m\n\ntype L[T any] struct{}\n\ntype S struct {\n\tL[int]\n\t*L[string]\n}\n", "embedded generic fields"},
		{"chan-of-chan", "package m\n\nvar C chan<- <-chan int\n", "a channel of channels"},
		{"labeled-empty", "package m\n\nfunc F() {\nL:\n}\n", "a label before the closing brace"},
		{"imag-literals", "package m\n\nvar X = []complex128{1i, 0x1p-2i, 1_0i}\n", "imaginary literal forms"},
	} {
		g := ps("edge/"+e.name, Success, "edge", e.summary, e.src)
		if e.name == "no-final-newline" {
			g.noFinalNewline = "a.go"
		}
		out = append(out, g)
	}
	return out
}

const longString = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
