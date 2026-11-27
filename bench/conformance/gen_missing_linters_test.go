package conformance

type missingCase struct{ name, src, summary string }

func missingSet(linter string, find, clean []missingCase) []gen {
	var out []gen
	for _, c := range find {
		out = append(out, hosted(linter, c.name, Finding, c.summary, "a.go", "package m\n\n"+c.src))
	}
	for _, c := range clean {
		out = append(out, hosted(linter, "clean-"+c.name, Success, c.summary, "a.go", "package m\n\n"+c.src))
	}
	if len(find) > 0 {
		c := find[0]
		out = append(out,
			hosted(linter, "test-"+c.name, Finding, c.summary+" in a test file", "a.go", "package m\n", "a_test.go", "package m\n\n"+c.src),
			hosted(linter, "nested-"+c.name, Finding, c.summary+" in a nested package", "a.go", "package m\n", "internal/x/x.go", "package x\n\n"+c.src),
		)
	}
	return out
}

func missingLinterScenarios() []gen {
	var out []gen
	out = append(out, missingSet("err113", []missingCase{
		{"dynamic", "import \"errors\"\n\nfunc F() error { return errors.New(\"boom\") }\n", "an error created inside a function"},
	}, []missingCase{
		{"sentinel", "import \"errors\"\n\nvar ErrBoom = errors.New(\"boom\")\n\nfunc F() error { return ErrBoom }\n", "a package-level sentinel error"},
		{"is", "import \"errors\"\n\nvar ErrBoom = errors.New(\"boom\")\n\nfunc F(err error) bool { return errors.Is(err, ErrBoom) }\n", "errors.Is"},
	})...)
	out = append(out, missingSet("forcetypeassert", []missingCase{
		{"unchecked", "func F(x any) int { return x.(int) }\n", "an unchecked type assertion"},
	}, []missingCase{
		{"checked", "func F(x any) int {\n\tn, ok := x.(int)\n\tif !ok {\n\t\treturn 0\n\t}\n\treturn n\n}\n", "a type assertion with the ok result"},
	})...)
	out = append(out, missingSet("gochecknoglobals", []missingCase{
		{"var", "var counter = 0\n\nfunc F() int { return counter }\n", "a package variable that is not an error"},
	}, []missingCase{
		{"error", "import \"errors\"\n\nvar ErrBoom = errors.New(\"boom\")\n\nfunc F() error { return ErrBoom }\n", "a package variable that is an error"},
		{"const", "const Limit = 3\n\nfunc F() int { return Limit }\n", "a constant"},
	})...)
	out = append(out, missingSet("noinlineerr", []missingCase{
		{"inline", "import \"os\"\n\nfunc F() error {\n\tif err := os.Remove(\"x\"); err != nil {\n\t\treturn err\n\t}\n\treturn nil\n}\n", "an error declared in an if"},
	}, []missingCase{
		{"separate", "import \"os\"\n\nfunc F() error {\n\terr := os.Remove(\"x\")\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn nil\n}\n", "an error declared on its own line"},
	})...)
	return out
}
