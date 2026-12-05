package conformance

type wrapcheckCase struct{ name, src, summary string }

func wrapcheckSet(find, clean []wrapcheckCase) []gen {
	var out []gen
	for _, c := range find {
		out = append(out, hosted("wrapcheck", c.name, Finding, c.summary, "a.go", "package m\n\n"+c.src))
	}
	for _, c := range clean {
		out = append(out, hosted("wrapcheck", "clean-"+c.name, Success, c.summary, "a.go", "package m\n\n"+c.src))
	}
	if len(find) > 0 {
		c := find[0]
		out = append(out,
			hosted("wrapcheck", "test-"+c.name, Finding, c.summary+" in a test file", "a.go", "package m\n", "a_test.go", "package m\n\n"+c.src),
			hosted("wrapcheck", "nested-"+c.name, Finding, c.summary+" in a nested package", "a.go", "package m\n", "internal/x/x.go", "package x\n\n"+c.src),
		)
	}
	return out
}

func wrapcheckSettingScenario(name, category, setting, summary, src string) gen {
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [wrapcheck]\n  settings:\n    wrapcheck:\n      " + setting + "\n"
	return golangci("wrapcheck/"+name, category, "wrapcheck setting read-through", "", summary, ".golangci.yml", cfg, "a.go", "package m\n\n"+src)
}

const wrapcheckOpenSrc = "import \"os\"\n\nfunc F() error {\n\t_, err := os.Open(\"x\")\n\treturn err\n}\n"

const wrapcheckInternalSrc = "func g() error { return nil }\n\nfunc F() error {\n\treturn g()\n}\n"

func wrapcheckScenarios() []gen {
	out := wrapcheckSet([]wrapcheckCase{
		{"external-short-assign", wrapcheckOpenSrc, "an error from another package returned unwrapped"},
		{"external-direct", "import \"os\"\n\nfunc F() error {\n\treturn os.Remove(\"x\")\n}\n", "a call into another package returned directly"},
		{"interface-method", "type I interface{ Do() error }\n\nfunc F(i I) error {\n\treturn i.Do()\n}\n", "an exported interface method error returned unwrapped"},
	}, []wrapcheckCase{
		{"wrapped", "import (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc F() error {\n\t_, err := os.Open(\"x\")\n\treturn fmt.Errorf(\"open: %w\", err)\n}\n", "an error wrapped with fmt.Errorf"},
		{"ignored-sig", "import \"fmt\"\n\nfunc F() error {\n\treturn fmt.Errorf(\"x\")\n}\n", "a default ignored signature"},
		{"internal-default", wrapcheckInternalSrc, "a package-internal error with the default settings"},
	})
	return append(out,
		wrapcheckSettingScenario("report-internal", Finding, "report-internal-errors: true", "a package-internal error reported when enabled", wrapcheckInternalSrc),
		wrapcheckSettingScenario("extra-ignore", Success, "extra-ignore-sigs: [\".Open(\"]", "an extra ignored signature", wrapcheckOpenSrc),
		wrapcheckSettingScenario("ignore-package", Success, "ignore-package-globs: [\"os\"]", "an ignored package glob", wrapcheckOpenSrc),
	)
}
