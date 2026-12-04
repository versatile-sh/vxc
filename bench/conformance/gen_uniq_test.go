package conformance

import "strings"

const uniqPairSrc = "package m\n\nimport \"fmt\"\n\nfunc F(a int) int {\n\tif a > 0 {\n\t\tif a > 1 {\n\t\t\treturn 1\n\t\t}\n\t}\n\treturn 0\n}\n\nfunc f(a, b int) (n int) {\n\tn = a\n\treturn n\n}\n\nfunc G() { fmt.Printf(\"%d\", \"x\") }\n\nfunc H() {\n\n\t_ = 1\n}\n\nvar _ = f(1, 2) + f(3, 2)\n"

const uniqPairSettings = "  settings:\n    cyclop:\n      max-complexity: 1\n    funlen:\n      lines: 1\n      statements: 1\n    gocognit:\n      min-complexity: 1\n    gocyclo:\n      min-complexity: 1\n"

func uniqPairScenarios() []gen {
	var out []gen
	for _, p := range []struct{ winner, loser, summary string }{
		{"gocognit", "cyclop", "gocognit and cyclop on one line: gocognit wins on both sides"},
		{"gocognit", "funlen", "gocognit and funlen on one line: gocognit wins on both sides"},
		{"gocognit", "gocyclo", "gocognit and gocyclo on one line: gocognit wins on both sides"},
		{"gocyclo", "cyclop", "gocyclo and cyclop on one line: gocyclo wins on both sides"},
		{"cyclop", "funlen", "cyclop and funlen on one line: cyclop wins on both sides"},
		{"revive", "govet", "revive and govet on one line: revive wins on both sides"},
		{"revive", "whitespace", "revive and whitespace on one line: revive wins on both sides"},
		{"revive", "unparam", "revive and unparam on one line: revive wins on both sides"},
		{"nonamedreturns", "unparam", "nonamedreturns and unparam on one line: nonamedreturns wins on both sides"},
	} {
		cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + p.loser + ", " + p.winner + "]\n" + uniqPairSettings + "issues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n"
		out = append(out, golangci("uniq-by-line/"+p.winner+"-over-"+p.loser, Finding, "exit uniq-by-line read-through", "", p.summary, "a.go", uniqPairSrc, ".golangci.yml", cfg))
	}
	all := []string{"cyclop", "funlen", "gocognit", "gocyclo", "revive", "unparam", "govet", "whitespace", "nonamedreturns"}
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + strings.Join(all, ", ") + "]\n" + uniqPairSettings + "issues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n"
	return append(out, golangci("uniq-by-line/all-nine", Finding, "exit uniq-by-line read-through", "", "nine linters on the same lines: one finding per line, from the linter golangci-lint emits first", "a.go", uniqPairSrc, ".golangci.yml", cfg))
}
