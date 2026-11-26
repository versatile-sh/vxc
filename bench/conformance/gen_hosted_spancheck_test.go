package conformance

const trSource = "package tr\n\ntype Span interface{ End() }\n\nfunc Start() Span { return nil }\n"

func spancheckScenarios() []gen {
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [spancheck]\n  settings:\n    spancheck:\n      extra-start-span-signatures:\n        - example.com/m/tr.Start:opentelemetry\n"
	const imp = "import \"example.com/m/tr\"\n\n"
	scenario := func(name, category, summary string, files ...string) gen {
		return golangci("spancheck/"+name, category, "spancheck hosted read-through", "", summary, append([]string{".golangci.yml", cfg, "tr/tr.go", trSource}, files...)...)
	}
	noEnd := imp + "func F() {\n\tspan := tr.Start()\n\t_ = span\n}\n"
	return []gen{
		scenario("no-end", Finding, "a span never ended", "a.go", "package m\n\n"+noEnd),
		scenario("unassigned", Finding, "a span dropped", "a.go", "package m\n\n"+imp+"func F() { tr.Start() }\n"),
		scenario("clean-ended", Success, "a span ended by a defer", "a.go", "package m\n\n"+imp+"func F() {\n\tspan := tr.Start()\n\tdefer span.End()\n}\n"),
		scenario("test-no-end", Finding, "a span never ended in a test file", "a.go", "package m\n", "a_test.go", "package m\n\n"+noEnd),
		scenario("nested-no-end", Finding, "a span never ended in a nested package", "a.go", "package m\n", "internal/x/x.go", "package x\n\n"+noEnd),
	}
}
