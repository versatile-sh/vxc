package conformance

import (
	"fmt"
	"strings"
)

type reviveRule struct {
	name, snippet, args string
}

var reviveRules = []reviveRule{
	{"unused-parameter", "func U(a int) {}\n", ""},
	{"exported", "func Exported() {}\n", ""},
	{"var-naming", "var my_var = 1\n\nvar _ = my_var\n", ""},
	{"receiver-naming", "type T struct{}\n\nfunc (t *T) A() {}\n\nfunc (s *T) B() {}\n", ""},
	{"empty-block", "func E(x bool) {\n\tif x {\n\t}\n}\n", ""},
	{"unreachable-code", "func Uc() int {\n\treturn 1\n\tprintln()\n\treturn 2\n}\n", ""},
	{"redefines-builtin-id", "var len = 3\n\nvar _ = len\n", ""},
	{"bool-literal-in-expr", "func B(x bool) bool { return x == true }\n", ""},
	{"indent-error-flow", "func I(err error) error {\n\tif err != nil {\n\t\treturn err\n\t} else {\n\t\treturn nil\n\t}\n}\n", ""},
	{"flag-parameter", "func F(b bool) int {\n\tif b {\n\t\treturn 1\n\t}\n\treturn 0\n}\n", ""},
	{"error-return", "func R() (error, int) { return nil, 1 }\n", ""},
	{"function-length", "func L() {\n\tx := 1\n\t_ = x\n}\n", "1, 1"},
	{"argument-limit", "func Many(a, b, c int) int { return a + b + c }\n", "2"},
	{"line-length-limit", "var LongLine = \"this line is definitely longer than thirty characters\"\n", "30"},
	{"cognitive-complexity", "func C(x int) int {\n\tif x > 0 {\n\t\tif x > 1 {\n\t\t\treturn 2\n\t\t}\n\t}\n\treturn 0\n}\n", "1"},
	{"import-shadowing", "func S() {\n\tstrings := \"x\"\n\t_ = strings\n}\n", ""},
	{"unused-receiver", "type Ur struct{}\n\nfunc (u Ur) Unused() {}\n", ""},
}

var reviveOmnibus = func() string {
	var b strings.Builder
	b.WriteString("package m\n\nimport \"strings\"\n\nvar _ = strings.ToUpper\n\n")
	for _, r := range reviveRules {
		b.WriteString(r.snippet)
		b.WriteString("\n")
	}
	return b.String()
}()

func reviveConfigs(r reviveRule) []struct{ name, toml string } {
	out := []struct{ name, toml string }{
		{"on", fmt.Sprintf("[rule.%s]\n", r.name)},
		{"severity-error", fmt.Sprintf("[rule.%s]\n  severity = \"error\"\n", r.name)},
		{"top-severity-error", fmt.Sprintf("severity = \"error\"\n[rule.%s]\n", r.name)},
		{"disabled", fmt.Sprintf("[rule.%s]\n  disabled = true\n", r.name)},
		{"exclude-match", fmt.Sprintf("[rule.%s]\n  exclude = [\"a.go\"]\n", r.name)},
		{"exclude-other", fmt.Sprintf("[rule.%s]\n  exclude = [\"other.go\"]\n", r.name)},
		{"confidence-high", fmt.Sprintf("confidence = 0.99\n[rule.%s]\n", r.name)},
	}
	if r.args != "" {
		out = append(out, struct{ name, toml string }{"arguments", fmt.Sprintf("[rule.%s]\n  arguments = [%s]\n", r.name, r.args)})
	}
	return out
}

func reviveScenarios() []gen {
	var out []gen
	for _, r := range reviveRules {
		for _, c := range reviveConfigs(r) {
			for _, fx := range []struct{ name, src string }{
				{"focus", "package m\n\n" + r.snippet},
				{"omnibus", reviveOmnibus},
			} {
				if fx.name == "omnibus" && c.name != "on" {
					continue
				}
				out = append(out, gen{
					name:     "revive/" + r.name + "/" + c.name + "-" + fx.name,
					tool:     "vxlint",
					peers:    "revive",
					category: Edge,
					tags:     "vxlint revive read-through",
					summary:  fmt.Sprintf("revive.toml with %s for %s on the %s file: vxlint runs the hosted revive, as revive -config does", c.name, r.name, fx.name),
					args:     "-config revive.toml",
					files:    []string{"go.mod", gomod("example.com/m"), "revive.toml", c.toml, "a.go", fx.src, "other.go", "package m\n\nfunc Other() {}\n"},
				})
			}
		}
	}
	return out
}
