package conformance

import (
	"fmt"
	"strings"
)

func gplCfg(linter, settings string) string {
	var indented strings.Builder
	for _, l := range strings.SplitAfter(settings, "\n") {
		if l != "" {
			indented.WriteString("  " + l)
		}
	}
	settings = indented.String()
	return fmt.Sprintf("version: \"2\"\nlinters:\n  default: none\n  enable: [%s]\n  settings:\n%s  exclusions:\n    generated: disable\noutput:\n  formats:\n    text:\n      path: stdout\n      print-issued-lines: false\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n", linter, settings)
}

var gplCleanCases = map[string]bool{
	"goheader/template-const-ok":   true,
	"goheader/template-regexp-ok":  true,
	"goheader/template-path":       true,
	"goheader/no-template":         true,
	"grouper/default":              true,
	"lll/lll-default":              true,
	"lll/lll-line-120":             true,
	"nolintlint/allow-unused-true": true,
}

func gplc(name, rule, linter, settings string, files ...string) gen {
	files = append([]string{".golangci.yml", gplCfg(linter, settings)}, files...)
	_ = rule
	category := Finding
	if gplCleanCases[name] {
		category = Success
	}
	return golangci("gpl/"+name, category, "gpl-parity read-through", "", "setting "+name, files...)
}

const gplDogsledSrc = "package m\n\nfunc f() (int, int, int, int) { return 1, 2, 3, 4 }\n\nfunc F() {\n\t_, _, _, _ = f()\n\ta, _, _, _ := f()\n\tb, c, _, _ := f()\n\t_ = a + b + c\n\t_, _, _, d := f()\n\t_ = d\n}\n"

const gplLllSrc = "package m\n\n// This comment line is intentionally long enough to exceed a forty column limit.\nfunc F() string {\n\treturn \"a string literal that is long enough to pass a limit of forty\"\n}\n"

const gplGrouperSrc = "package m\n\nimport \"fmt\"\nimport \"strings\"\n\nconst A = 1\nconst B = 2\n\ntype T int\ntype U int\n\nvar X = 1\nvar Y = 2\n\nvar (\n\tZ = 3\n)\n\nfunc F() {\n\tfmt.Println(strings.ToUpper(\"x\"), A+B, T(U(2)), X+Y+Z)\n}\n"

const gplGoheaderOK = "// Copyright Acme\n\npackage m\n\nfunc F() {}\n"

const gplGosmoSrc = "package m\n\nimport \"time\"\n\nvar han = \"中文\"\nvar cyr = \"привет\"\nvar loc = time.Local\n\nfunc F() string { return han + cyr }\n"

const gplNamedSrc = "package m\n\nimport \"errors\"\n\nfunc A() (n int) { return 1 }\n\nfunc B() (err error) { return errors.New(\"x\") }\n\nfunc C() (err error) {\n\tdefer func() { err = nil }()\n\treturn nil\n}\n\nfunc D() (_ int) { return 1 }\n\nfunc E() (int, error) { return 0, nil }\n"

const gplDepSrc = "package m\n\nimport (\n\t\"fmt\"\n\t\"log\"\n\t_ \"github.com/n\"\n)\n\nfunc F() { fmt.Println(log.Prefix()) }\n"

const gplNolintSrc = "package m\n\n//nolint:errcheck\nfunc A() {}\n\n//nolint:errcheck // reason here\nfunc B() {}\n\n//nolint\nfunc C() {}\n\n//nolint:gochecknoinits // ok\nfunc D() {}\n"

func gplDogsled() []gen {
	var out []gen
	for _, v := range []struct{ name, s string }{
		{"dogsled-default", "  dogsled: {}\n"},
		{"dogsled-null", "  dogsled:\n"},
		{"dogsled-max-0", "  dogsled:\n    max-blank-identifiers: 0\n"},
		{"dogsled-max-1", "  dogsled:\n    max-blank-identifiers: 1\n"},
		{"dogsled-max-3", "  dogsled:\n    max-blank-identifiers: 3\n"},
		{"dogsled-max-negative", "  dogsled:\n    max-blank-identifiers: -1\n"},
	} {
		out = append(out, gplc("dogsled/"+v.name, "blank-assign", "dogsled", v.s, "a.go", gplDogsledSrc))
	}
	return out
}

func gplLll() []gen {
	var out []gen
	for _, v := range []struct{ name, s string }{
		{"lll-default", "  lll: {}\n"},
		{"lll-line-40-tab-1", "  lll:\n    line-length: 40\n    tab-width: 1\n"},
		{"lll-line-40-tab-4", "  lll:\n    line-length: 40\n    tab-width: 4\n"},
		{"lll-line-120", "  lll:\n    line-length: 120\n    tab-width: 1\n"},
		{"lll-line-60-tab-8", "  lll:\n    line-length: 60\n    tab-width: 8\n"},
	} {
		out = append(out, gplc("lll/"+v.name, "max-line-length", "lll", v.s, "a.go", gplLllSrc))
	}
	return out
}

func gplGrouper() []gen {
	var out []gen
	for _, k := range []string{"const-require-single-const", "const-require-grouping", "import-require-single-import", "import-require-grouping", "type-require-single-type", "type-require-grouping", "var-require-single-var", "var-require-grouping"} {
		out = append(out, gplc("grouper/"+k, "decl-groups", "grouper", "  grouper:\n    "+k+": true\n", "a.go", gplGrouperSrc))
	}
	out = append(out,
		gplc("grouper/default", "decl-groups", "grouper", "  grouper: {}\n", "a.go", gplGrouperSrc),
		gplc("grouper/all-true", "decl-groups", "grouper", "  grouper:\n    const-require-single-const: true\n    const-require-grouping: true\n    import-require-single-import: true\n    import-require-grouping: true\n    type-require-single-type: true\n    type-require-grouping: true\n    var-require-single-var: true\n    var-require-grouping: true\n", "a.go", gplGrouperSrc),
	)
	return out
}

func gplGoheader() []gen {
	header := func(name, settings string, files ...string) gen {
		return gplc("goheader/"+name, "file-header", "goheader", settings, files...)
	}
	return []gen{
		header("template-const-ok", "  goheader:\n    template: \"Copyright {{ AUTHOR }}\"\n    values:\n      const:\n        AUTHOR: Acme\n", "a.go", gplGoheaderOK),
		header("template-const-mismatch", "  goheader:\n    template: \"Copyright {{ AUTHOR }}\"\n    values:\n      const:\n        AUTHOR: Acme\n", "a.go", "// Copyright Other\n\npackage m\n\nfunc F() {}\n"),
		header("template-missing-header", "  goheader:\n    template: \"Copyright {{ AUTHOR }}\"\n    values:\n      const:\n        AUTHOR: Acme\n", "a.go", "package m\n\nfunc F() {}\n"),
		header("template-regexp-ok", "  goheader:\n    template: \"Copyright {{ AUTHOR }}\"\n    values:\n      regexp:\n        AUTHOR: '[A-Z][a-z]+'\n", "a.go", gplGoheaderOK),
		header("template-regexp-mismatch", "  goheader:\n    template: \"Copyright {{ AUTHOR }}\"\n    values:\n      regexp:\n        AUTHOR: '[A-Z][a-z]+'\n", "a.go", "// Copyright acme\n\npackage m\n\nfunc F() {}\n"),
		header("template-path", "  goheader:\n    template-path: header.txt\n    values:\n      const:\n        AUTHOR: Acme\n", "header.txt", "Copyright {{ AUTHOR }}\n", "a.go", gplGoheaderOK),
		header("no-template", "  goheader: {}\n", "a.go", gplGoheaderOK),
	}
}

func gplGosmopolitan() []gen {
	return []gen{
		gplc("gosmopolitan/default", "gosmopolitan", "gosmopolitan", "  gosmopolitan: {}\n", "a.go", gplGosmoSrc),
		gplc("gosmopolitan/allow-time-local", "gosmopolitan", "gosmopolitan", "  gosmopolitan:\n    allow-time-local: true\n", "a.go", gplGosmoSrc),
		gplc("gosmopolitan/watch-cyrillic", "gosmopolitan", "gosmopolitan", "  gosmopolitan:\n    watch-for-scripts:\n      - Cyrillic\n", "a.go", gplGosmoSrc),
		gplc("gosmopolitan/watch-han-cyrillic", "gosmopolitan", "gosmopolitan", "  gosmopolitan:\n    watch-for-scripts:\n      - Han\n      - Cyrillic\n", "a.go", gplGosmoSrc),
		gplc("gosmopolitan/escape-hatch", "gosmopolitan", "gosmopolitan", "  gosmopolitan:\n    escape-hatches:\n      - example.com/m.Keep\n", "a.go", gplGosmoSrc+"\nfunc Keep(s string) string { return s }\n\nvar kept = Keep(\"中\")\n"),
	}
}

func gplNamedResult() []gen {
	return []gen{
		gplc("nonamedreturns/default", "named-result", "nonamedreturns", "  nonamedreturns: {}\n", "a.go", gplNamedSrc),
		gplc("nonamedreturns/report-error-in-defer", "named-result", "nonamedreturns", "  nonamedreturns:\n    report-error-in-defer: true\n", "a.go", gplNamedSrc),
		gplc("nonamedreturns/allow-unused-named-returns", "named-result", "nonamedreturns", "  nonamedreturns:\n    allow-unused-named-returns: true\n", "a.go", gplNamedSrc),
		gplc("nonamedreturns/both", "named-result", "nonamedreturns", "  nonamedreturns:\n    report-error-in-defer: true\n    allow-unused-named-returns: true\n", "a.go", gplNamedSrc),
	}
}

func gplDepguard() []gen {
	dep := func(name, settings string, files ...string) gen {
		return gplc("import-policy/"+name, "import-policy", "depguard", settings, files...)
	}
	return []gen{
		dep("list-mode-original", "  depguard:\n    rules:\n      main:\n        deny:\n          - pkg: log\n            desc: no log\n", "a.go", gplDepSrc),
		dep("list-mode-lax", "  depguard:\n    rules:\n      main:\n        list-mode: lax\n        allow:\n          - fmt\n        deny:\n          - pkg: log\n            desc: no log\n", "a.go", gplDepSrc),
		dep("list-mode-strict", "  depguard:\n    rules:\n      main:\n        list-mode: strict\n        allow:\n          - fmt\n", "a.go", gplDepSrc),
		dep("gostd-strict", "  depguard:\n    rules:\n      main:\n        list-mode: strict\n        allow:\n          - $gostd\n", "a.go", gplDepSrc),
		dep("files-selects", "  depguard:\n    rules:\n      main:\n        files:\n          - \"**/sub/**\"\n        deny:\n          - pkg: log\n", "a.go", gplDepSrc, "sub/x.go", gplDepSrc),
		dep("base-path-file", "  depguard:\n    rules:\n      main:\n        files:\n          - \"${base-path}/a.go\"\n        deny:\n          - pkg: log\n", "a.go", gplDepSrc),
		dep("no-rules", "  depguard: {}\n", "a.go", gplDepSrc),
	}
}

func gplNolintlint() []gen {
	nl := func(name, settings string) gen {
		return gplc("nolintlint/"+name, "nolint-unused", "nolintlint", settings, "a.go", gplNolintSrc)
	}
	return []gen{
		nl("default", "  nolintlint: {}\n"),
		nl("allow-unused-true", "  nolintlint:\n    allow-unused: true\n"),
		nl("require-explanation", "  nolintlint:\n    require-explanation: true\n"),
		nl("require-specific", "  nolintlint:\n    require-specific: true\n"),
		nl("allow-no-explanation", "  nolintlint:\n    allow-no-explanation:\n      - gochecknoinits\n    require-explanation: true\n"),
	}
}

func gplScenarios() []gen {
	return concat(gplDogsled(), gplLll(), gplGrouper(), gplGoheader(), gplGosmopolitan(), gplNamedResult(), gplDepguard(), gplNolintlint())
}
