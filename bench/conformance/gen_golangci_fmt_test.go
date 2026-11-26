package conformance

import (
	"fmt"
	"strings"
)

type golangciFmtConfig struct {
	name, yaml string
}

func golangciFmtConfigs() []golangciFmtConfig {
	var out []golangciFmtConfig
	out = append(out, golangciFmtConfig{"empty", "version: \"2\"\nformatters:\n  enable: []\n"})
	for _, maxLen := range []int{20, 40, 60, 80} {
		for _, comments := range []bool{false, true} {
			out = append(out, golangciFmtConfig{
				fmt.Sprintf("golines-max-%d-comments-%t", maxLen, comments),
				fmt.Sprintf("version: \"2\"\nformatters:\n  enable: [golines]\n  settings:\n    golines:\n      max-len: %d\n      shorten-comments: %t\n", maxLen, comments),
			})
		}
	}
	for _, flags := range [][]string{nil, {"group-params"}, {"clothe-returns"}, {"balance-calls"}, {"group-params", "clothe-returns"}, {"group-params", "balance-calls"}, {"clothe-returns", "balance-calls"}, {"group-params", "clothe-returns", "balance-calls"}} {
		var b strings.Builder
		b.WriteString("version: \"2\"\nformatters:\n  enable: [gofumpt]\n  settings:\n    gofumpt:\n      extra:\n")
		if len(flags) == 0 {
			b.WriteString("        group-params: false\n")
		}
		for _, f := range flags {
			fmt.Fprintf(&b, "        %s: true\n", f)
		}
		out = append(out, golangciFmtConfig{"gofumpt-extra-" + strings.Join(orNone(flags), "-"), b.String()})
	}
	for _, prefixes := range [][]string{{"example.com/m"}, {"github.com/x"}, {"example.com/m", "github.com/x"}, {"example.com"}} {
		out = append(out, golangciFmtConfig{"goimports-local-" + strings.NewReplacer("/", "-", ".", "-").Replace(strings.Join(prefixes, "-")),
			"version: \"2\"\nformatters:\n  enable: [goimports]\n  settings:\n    goimports:\n      local-prefixes: [" + strings.Join(prefixes, ", ") + "]\n"})
	}
	sections := map[string][]string{
		"std-default":          {"standard", "default"},
		"std-default-prefix":   {"standard", "default", "prefix(example.com/m)"},
		"std-prefix-default":   {"standard", "prefix(github.com)", "default"},
		"std-default-two-pref": {"standard", "default", "prefix(example.com/m)", "prefix(github.com)"},
	}
	for _, name := range []string{"std-default", "std-default-prefix", "std-prefix-default", "std-default-two-pref"} {
		out = append(out, golangciFmtConfig{"gci-sections-" + name, gciYAML(sections[name], false)})
	}
	out = append(out, golangciFmtConfig{"gci-sections-no-lex-order", gciYAML(sections["std-default-prefix"], true)})
	out = append(out, golangciFmtConfig{"all-formatters",
		"version: \"2\"\nformatters:\n  enable: [gofmt, gofumpt, goimports, gci, golines]\n  settings:\n    gofumpt:\n      extra:\n        group-params: true\n    goimports:\n      local-prefixes: [example.com/m]\n    gci:\n      sections: [standard, default, prefix(example.com/m)]\n    golines:\n      max-len: 40\n"})
	return out
}

func gciYAML(sections []string, noLexOrder bool) string {
	var b strings.Builder
	b.WriteString("version: \"2\"\nformatters:\n  enable: [gci]\n  settings:\n    gci:\n      sections: [" + strings.Join(sections, ", ") + "]\n")
	if noLexOrder {
		b.WriteString("      no-lex-order: true\n")
	}
	return b.String()
}

func orNone(flags []string) []string {
	if len(flags) == 0 {
		return []string{"none"}
	}
	return flags
}

var golangciFmtFixtures = []struct{ name, src string }{
	{"imports", "package m\n\nimport (\n\t\"github.com/x/y\"\n\t\"fmt\"\n\t\"example.com/m/z\"\n\t\"os\"\n)\n\nvar _ = fmt.Sprint\nvar _ = os.Args\nvar _ = y.X\nvar _ = z.A\n"},
	{"params", "package m\n\nfunc F(a int, b int, c string) (x int, err error) {\n\treturn a + b, nil\n}\n\nfunc G(s []int) (n int) {\n\tn = len(s)\n\treturn\n}\n"},
	{"long-call", "package m\n\nimport \"fmt\"\n\n// Long is documented with a comment that goes well past the limit of most settings used here.\nfunc Long() {\n\tfmt.Println(\"alpha one\", \"beta two\", \"gamma three\", \"delta four\", \"epsilon five\")\n}\n"},
	{"mixed", "package m\n\nimport (\n\t\"strings\"\n\t\"fmt\"\n)\n\ntype T struct {\n\tA int `json:\"a\"`\n\tBbbb string `json:\"b\"`\n}\n\nvar (\n\tx = 1\n\tyy = \"s\"\n)\n\nfunc F(t T) string { return strings.Repeat(fmt.Sprint(t.A), 2) }\n"},
}

func golangciFmtScenarios() []gen {
	var out []gen
	for _, c := range golangciFmtConfigs() {
		for _, f := range golangciFmtFixtures {
			out = append(out, gen{
				name:     "golangci/" + c.name + "/" + f.name,
				tool:     "vxfmt",
				peers:    "golangci-fmt",
				category: Edge,
				tags:     "vxfmt golangci",
				summary:  fmt.Sprintf("the %s fixture under the golangci-lint formatter config %s, which vxfmt reads with no flags", f.name, c.name),
				files:    []string{"go.mod", gomod("example.com/m"), ".golangci.yml", c.yaml, "a.go", f.src},
			})
		}
	}
	return out
}
