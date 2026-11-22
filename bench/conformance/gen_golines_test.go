package conformance

import "fmt"

func golinesScenarios() []gen {
	var out []gen
	for _, s := range []struct{ name, summary, src, category string }{
		{"call-args", "a call with arguments past the limit", "package m\n\nfunc g(a, b, c, d string) string { return a + b + c + d }\n\nvar X = g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n", Finding},
		{"nested-call", "a call nested in a call", "package m\n\nfunc g(a, b string) string { return a + b }\n\nvar X = g(g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\"), g(\"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\"))\n", Finding},
		{"method-chain", "a chain of method calls split at the dots", "package m\n\ntype T struct{}\n\nfunc (T) Aaaa() T { return T{} }\n\nfunc (T) Bbbb(string) T { return T{} }\n\nvar X = T{}.Aaaa().Bbbb(\"aaaaaaaaaaaaaaaaaaaa\").Aaaa().Bbbb(\"bbbbbbbbbbbbbbbbbbbbbbbb\").Aaaa().Bbbb(\"cccccccccccccccccccccccccc\")\n", Finding},
		{"params", "a function declaration with long parameters", "package m\n\nfunc Long(aaaaaaaaaaaaaaaaaaaa int, bbbbbbbbbbbbbbbbbbbbbbbb string, cccccccccccccccccccccccccc float64, dddddddddddddddddddddddddd bool) {}\n", Finding},
		{"results", "a function declaration with long results", "package m\n\nfunc Long(a int) (aaaaaaaaaaaaaaaaaaaa int, bbbbbbbbbbbbbbbbbbbbbbbb string, cccccccccccccccccccccccccc float64, dddddddddddddddddddddddddd error) { return }\n", Finding},
		{"method-params", "a method declaration with long parameters", "package m\n\ntype T struct{}\n\nfunc (t *T) Long(aaaaaaaaaaaaaaaaaaaa int, bbbbbbbbbbbbbbbbbbbbbbbb string, cccccccccccccccccccccccccc float64, dddddddddddddddddddddddddd bool) {}\n", Finding},
		{"func-type", "a long function type declaration is left alone", "package m\n\ntype H func(aaaaaaaaaaaaaaaaaaaa int, bbbbbbbbbbbbbbbbbbbbbbbb string, cccccccccccccccccccccccccc float64, dddddddddddddddddddddddddd bool)\n", Success},
		{"composite-slice", "a slice literal past the limit", "package m\n\nvar X = []string{\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\"}\n", Finding},
		{"composite-struct", "a struct literal past the limit", "package m\n\ntype T struct{ A, B, C, D string }\n\nvar X = T{A: \"aaaaaaaaaaaaaaaaaaaa\", B: \"bbbbbbbbbbbbbbbbbbbbbbbb\", C: \"cccccccccccccccccccccccccc\", D: \"dddddddddddddddddddddddddd\"}\n", Finding},
		{"composite-map", "a map literal past the limit", "package m\n\nvar X = map[string]string{\"a\": \"aaaaaaaaaaaaaaaaaaaa\", \"b\": \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"c\": \"cccccccccccccccccccccccccc\", \"d\": \"dddddddddddddddddddddddddd\"}\n", Finding},
		{"composite-blank", "a literal with a blank line between element groups", "package m\n\nvar X = map[string]string{\n\t\"a\": \"b\",\n\t\"cc\": \"dd\",\n\n\t\"aaaaaaaaaaaaaaaaaaaa\": \"bbbbbbbbbbbbbbbbbbbbbbbbccccccccccccccccccccccccccdddddddddddddddddddddddddd\", // trailing\n\t\"f\": \"g\",\n}\n", Finding},
		{"and-chain", "an && chain in an if condition", "package m\n\nfunc F(x int) bool {\n\tif aaaaaaaaaaaaaaaaaaaa(x) && bbbbbbbbbbbbbbbbbbbbbbbb(x) && cccccccccccccccccccccccccc(x) && dddddddddddddddddddddddddd(x) {\n\t\treturn true\n\t}\n\treturn false\n}\n\nfunc aaaaaaaaaaaaaaaaaaaa(int) bool { return true }\nfunc bbbbbbbbbbbbbbbbbbbbbbbb(int) bool { return true }\nfunc cccccccccccccccccccccccccc(int) bool { return true }\nfunc dddddddddddddddddddddddddd(int) bool { return true }\n", Finding},
		{"or-return", "a || chain in a return", "package m\n\nfunc F(x int) bool {\n\treturn aaaaaaaaaaaaaaaaaaaa(x) || bbbbbbbbbbbbbbbbbbbbbbbb(x) || cccccccccccccccccccccccccc(x) || dddddddddddddddddddddddddd(x)\n}\n\nfunc aaaaaaaaaaaaaaaaaaaa(int) bool { return true }\nfunc bbbbbbbbbbbbbbbbbbbbbbbb(int) bool { return true }\nfunc cccccccccccccccccccccccccc(int) bool { return true }\nfunc dddddddddddddddddddddddddd(int) bool { return true }\n", Finding},
		{"if-init", "a long if init is left alone and a long body line is split", "package m\n\nfunc g(a, b, c, d string) error { return nil }\n\nfunc F() error {\n\tif err := g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\"); err != nil {\n\t\treturn err\n\t}\n\treturn nil\n}\n", Finding},
		{"else-body", "a long call in an else block", "package m\n\nfunc g(a, b, c, d string) {}\n\nfunc F(x int) {\n\tif x > 0 {\n\t\treturn\n\t} else {\n\t\tg(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n\t}\n}\n", Finding},
		{"switch-case", "a long case list", "package m\n\nfunc F(s string) {\n\tswitch s {\n\tcase \"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\":\n\t}\n}\n", Finding},
		{"type-switch-body", "a long call in a type switch clause", "package m\n\nfunc g(a, b, c, d string) {}\n\nfunc F(v any) {\n\tswitch v.(type) {\n\tcase int:\n\t\tg(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n\t}\n}\n", Finding},
		{"return-values", "a return of long literals is left alone", "package m\n\nfunc F() (string, string, string, string) {\n\treturn \"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\"\n}\n", Success},
		{"assign", "a long assignment", "package m\n\nfunc g(a, b, c, d string) string { return a }\n\nfunc F() {\n\tx := g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n\t_ = x\n}\n", Finding},
		{"defer-go", "a long defer and a long go statement", "package m\n\nfunc g(a, b, c, d string) {}\n\nfunc F() {\n\tdefer g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n\tgo g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n}\n", Finding},
		{"closure", "a long call inside a function literal", "package m\n\nfunc g(a, b, c, d string) {}\n\nvar F = func() {\n\tg(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n}\n", Finding},
		{"interface-method", "an interface method with long parameters", "package m\n\ntype I interface {\n\tLong(aaaaaaaaaaaaaaaaaaaa int, bbbbbbbbbbbbbbbbbbbbbbbb string, cccccccccccccccccccccccccc float64, dddddddddddddddddddddddddd bool)\n}\n", Finding},
		{"var-decl", "a long package variable", "package m\n\nfunc g(a, b, c, d string) string { return a }\n\nvar X = g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n", Finding},
		{"generic-call", "a generic call with long arguments", "package m\n\nfunc G[T any](a, b, c, d T) T { return a }\n\nvar X = G[string](\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n", Finding},
		{"trailing-comment", "a long line with a trailing comment", "package m\n\nfunc g(a, b, c, d string) string { return a }\n\nvar X = g(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\") // trailing\n", Finding},
		{"long-comment", "a comment past the limit stays as is by default", "package m\n\n// aaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbb cccccccccccccccccccccccccc dddddddddddddddddddddddddd aaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbb\nvar X = 1\n", Success},
		{"short-lines", "lines under the limit are untouched", "package m\n\nfunc g(a, b string) string { return a + b }\n\nvar X = g(\"a\", \"b\")\n", Success},
		{"indented", "a long call indented four levels", "package m\n\nfunc g(a, b, c, d string) {}\n\nfunc F(x int) {\n\tif x > 0 {\n\t\tfor {\n\t\t\tif x > 1 {\n\t\t\t\tg(\"aaaaaaaaaaaaaaaaaaaa\", \"bbbbbbbbbbbbbbbbbbbbbbbb\", \"cccccccccccccccccccccccccc\", \"dddddddddddddddddddddddddd\")\n\t\t\t}\n\t\t}\n\t}\n}\n", Finding},
		{"string-too-long", "a string literal longer than the limit cannot be split", "package m\n\nvar X = \"aaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbbccccccccccccccccccccccccccddddddddddddddddddddddddddaaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbb\"\n", Success},
		{"struct-tags", "struct tags with several entries are aligned", "package m\n\ntype T struct {\n\tA int `json:\"a\" yaml:\"a,omitempty\" validate:\"required\"`\n\tBbbb string `json:\"b\" yaml:\"b\"`\n}\n", Finding},
		{"block-comment-line", "a long line inside a block comment is not marked", "package m\n\n/*\naaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbb cccccccccccccccccccccccccc dddddddddddddddddddddddddd aaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbb\n*/\nvar X = 1\n", Success},
		{"directive", "a long directive comment stays", "package m\n\n//go:generate go run aaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbb cccccccccccccccccccccccccc dddddddddddddddddddddddddd aaaaaaaaaaaaaaaaaaaa bbbbbbbbbbbbbbbbbbbbbbbb\nvar X = 1\n", Success},
	} {
		out = append(out, lf("golines/"+s.name, s.category, s.summary, s.src))
	}
	return append(out, golinesMatrix()...)
}

const golinesHelpers = "func g(a, b, c, d string) string { return a }\n\nfunc G[T any](a, b, c, d T) T { return a }\n\ntype T struct{ A, B, C, D string }\n\nfunc (T) Aaaa() T { return T{} }\n\nfunc (T) Bbbb(string) T { return T{} }\n\nfunc ok(string) bool { return true }\n"

func golinesMatrix() []gen {
	exprs := []struct{ name, expr string }{
		{"call", `g("aaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbb", "cccccccccccccccccccccccccc", "dddddddddddddddddddddddddd")`},
		{"nested-call", `g(g("aaaaaaaaaaaa", "bbbbbbbbbbbbbbbb", "cccccccccccccc", "dddd"), "bbbbbbbbbbbbbbbbbbbbbbbb", "cccccccccccccccccc", "dddddddddddddddd")`},
		{"generic", `G[string]("aaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbb", "cccccccccccccccccccccccccc", "dddddddddddddddddddddddddd")`},
		{"chain", `T{}.Aaaa().Bbbb("aaaaaaaaaaaaaaaaaaaa").Aaaa().Bbbb("bbbbbbbbbbbbbbbbbbbbbbbb").Aaaa().Bbbb("cccccccccccccccccccccccccc").A`},
		{"slice", `[]string{"aaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbb", "cccccccccccccccccccccccccc", "dddddddddddddddddddddddddd", "eeeeeeeeeeeeeeeeeeee"}[0]`},
		{"struct", `T{A: "aaaaaaaaaaaaaaaaaaaa", B: "bbbbbbbbbbbbbbbbbbbbbbbb", C: "cccccccccccccccccccccccccc", D: "dddddddddddddddddddddddddd"}.A`},
		{"map", `map[string]string{"a": "aaaaaaaaaaaaaaaaaaaa", "b": "bbbbbbbbbbbbbbbbbbbbbbbb", "c": "cccccccccccccccccccccccccc", "d": "dddddddddddddddddddddddddd"}["a"]`},
	}
	ctxs := []struct{ name, src string }{
		{"assign", "func F() {\n\tx := %s\n\t_ = x\n}\n"},
		{"defer", "func F() {\n\tdefer ok(%s)\n}\n"},
		{"go", "func F() {\n\tgo ok(%s)\n}\n"},
		{"closure", "var F = func() string {\n\tx := %s\n\treturn x\n}\n"},
		{"for", "func F() {\n\tfor i := 0; i < 1; i++ {\n\t\tx := %s\n\t\t_ = x\n\t}\n}\n"},
		{"switch", "func F(n int) {\n\tswitch n {\n\tcase 1:\n\t\tx := %s\n\t\t_ = x\n\t}\n}\n"},
		{"select", "func F(c chan int) {\n\tselect {\n\tcase <-c:\n\t\tx := %s\n\t\t_ = x\n\t}\n}\n"},
		{"method", "func (t T) M() {\n\tx := %s\n\t_ = x\n}\n"},
	}
	var out []gen
	for _, c := range ctxs {
		for _, e := range exprs {
			src := "package m\n\n" + golinesHelpers + "\n" + fmt.Sprintf(c.src, e.expr)
			category, summary := Finding, "a long "+e.name+" in a "+c.name+" line"
			if (e.name == "slice" || e.name == "map") && c.name != "defer" && c.name != "go" {
				category, summary = Success, "an indexed "+e.name+" literal outside a call is left alone in a "+c.name+" line"
			}
			out = append(out, lf("golines/matrix/"+c.name+"-"+e.name, category, summary, src))
		}
	}
	return out
}

func lf(name, category, summary, src string) gen {
	return gen{name: name, tool: "vxfmt", peers: "golines", category: category, tags: "vxfmt golines", summary: summary,
		files: []string{"go.mod", gomod("example.com/m"), "a.go", src}}
}
