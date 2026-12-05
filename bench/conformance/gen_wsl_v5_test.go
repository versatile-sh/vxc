package conformance

import "strings"

type wslV5Case struct{ name, src, summary string }

func wslV5Native(name, category, summary string, files ...string) gen {
	g := hosted("wsl_v5", name, category, summary, files...)
	g.tags = "wsl_v5 native"
	return g
}

func wslV5Set(find, clean []wslV5Case) []gen {
	var out []gen
	for _, c := range find {
		out = append(out, wslV5Native(c.name, Finding, c.summary, "a.go", "package m\n\n"+c.src))
	}
	for _, c := range clean {
		out = append(out, wslV5Native("clean-"+c.name, Success, c.summary, "a.go", "package m\n\n"+c.src))
	}
	if len(find) > 0 {
		c := find[0]
		out = append(out,
			wslV5Native("test-"+c.name, Finding, c.summary+" in a test file", "a.go", "package m\n", "a_test.go", "package m\n\n"+c.src),
			wslV5Native("nested-"+c.name, Finding, c.summary+" in a nested package", "a.go", "package m\n", "internal/x/x.go", "package x\n\n"+c.src),
		)
	}
	return out
}

const (
	wslV5FirstInBlockSrc = "func F(c bool) int {\n\tx := 1\n\tif c {\n\t\tx++\n\t}\n\n\treturn x\n}\n"
	wslV5WholeBlockSrc   = "func F(c bool) int {\n\tx := 1\n\tif c {\n\t\t_ = c\n\t\tx++\n\t}\n\n\treturn x\n}\n"
	wslV5BranchSrc       = "func F(n int) int {\n\tfor i := range n {\n\t\tn += i\n\t\tn += i\n\t\tn += i\n\t\tbreak\n\t}\n\n\treturn n\n}\n"
	wslV5CaseSrc         = "func F(n int) int {\n\tswitch n {\n\tcase 1:\n\t\tn++\n\t\tn++\n\tcase 2:\n\t\tn--\n\t}\n\n\treturn n\n}\n"
	wslV5CuddledIfSrc    = "func F(x int) int {\n\ty := x\n\tz := y + 1\n\tif z > 0 {\n\t\treturn z\n\t}\n\n\treturn 0\n}\n"
	wslV5CuddleSrc       = "func F(x int) int {\n\ta := x\n\tb := a\n\tc := b\n\tif c > 0 {\n\t\treturn c\n\t}\n\n\treturn 0\n}\n"
	wslV5ErrSrc          = "import \"os\"\n\nfunc F() error {\n\t_, err := os.Getwd()\n\n\tif err != nil {\n\t\treturn err\n\t}\n\n\treturn nil\n}\n"
)

func wslV5SettingScenarios() []gen {
	var out []gen
	for _, c := range []struct{ name, category, settings, src, summary string }{
		{"first-in-block-default", Success, "", wslV5FirstInBlockSrc, "a variable used first in the next block, default settings"},
		{"allow-first-in-block-false", Finding, "allow-first-in-block: false", wslV5FirstInBlockSrc, "a variable used first in the next block, allow-first-in-block off"},
		{"whole-block-default", Finding, "", wslV5WholeBlockSrc, "a variable used later in the next block, default settings"},
		{"allow-whole-block-true", Success, "allow-whole-block: true", wslV5WholeBlockSrc, "a variable used later in the next block, allow-whole-block on"},
		{"branch-default", Finding, "", wslV5BranchSrc, "a break after three lines, default settings"},
		{"branch-max-lines-5", Success, "branch-max-lines: 5", wslV5BranchSrc, "a break after three lines, branch-max-lines 5"},
		{"case-default", Success, "", wslV5CaseSrc, "a two-line case with no blank line after it, default settings"},
		{"case-max-lines-1", Finding, "case-max-lines: 1", wslV5CaseSrc, "a two-line case with no blank line after it, case-max-lines 1"},
		{"default-none", Success, "default: none", wslV5CuddledIfSrc, "two assignments cuddled with an if, default none"},
		{"default-none-enable-if", Finding, "default: none\n      enable: [if]", wslV5CuddledIfSrc, "two assignments cuddled with an if, only the if check enabled"},
		{"disable-if", Success, "disable: [if]", wslV5CuddledIfSrc, "two assignments cuddled with an if, the if check disabled"},
		{"err-default", Finding, "", wslV5ErrSrc, "an error check one blank line below its assignment, default settings"},
		{"disable-err", Success, "disable: [err]", wslV5ErrSrc, "an error check one blank line below its assignment, the err check disabled"},
		{"default-all", Finding, "default: all", wslV5ErrSrc, "an error check one blank line below its assignment, default all"},
		{"enable-err", Finding, "enable: [err]", wslV5ErrSrc, "an error check one blank line below its assignment, the err check enabled"},
		{"cuddle-default", Finding, "", wslV5CuddleSrc, "three assignments cuddled with an if, default settings"},
		{"cuddle-max-statements-3", Finding, "cuddle-max-statements: 3", wslV5CuddleSrc, "three assignments cuddled with an if, cuddle-max-statements 3: only the variables the if does not use are reported"},
		{"cuddle-group", Finding, "enable: [cuddle-group]", wslV5CuddleSrc, "three assignments cuddled with an if, the cuddle-group check enabled"},
		{"check-name-case", Success, "default: NONE\n      enable: [Err]", wslV5CuddleSrc, "a preset and a check named in another case"},
	} {
		cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [wsl_v5]\n"
		if c.settings != "" {
			cfg += "  settings:\n    wsl_v5:\n      " + c.settings + "\n"
		}
		out = append(out, golangci("wsl_v5/setting-"+c.name, c.category, "wsl_v5 native read-through", "", c.summary, ".golangci.yml", cfg, "a.go", "package m\n\n"+c.src))
	}
	return out
}

func wslV5Scenarios() []gen {
	return append(append(wslV5SettingScenarios(), wslV5V1Scenarios()...), wslV5Set([]wslV5Case{
		{"cuddled-if", "func F(x int) int {\n\ty := x\n\tz := y + 1\n\tif z > 0 {\n\t\treturn z\n\t}\n\n\treturn 0\n}\n", "two assignments cuddled with an if"},
		{"leading", "func F() {\n\n\t_ = 1\n}\n", "a block that starts with a blank line"},
	}, []wslV5Case{
		{"spaced", "func F(x int) int {\n\ty := x\n\n\tif y > 0 {\n\t\treturn y\n\t}\n\n\treturn 0\n}\n", "blank lines between the groups"},
	})...)
}

func wslV5V1Scenarios() []gen {
	const src = "package m\n\n// T is a pair.\ntype T struct {\n\tA int\n\tB int\n}\n\n// F returns a T with one field set.\nfunc F(n int) T {\n\tif n > 0 {\n\t\tn++\n\t}\n\treturn T{A: n}\n}\n"
	const cfg = "output:\n  show-stats: true\nlinters:\n  enable-all: true\n  disable:\n    - wsl\n    - exhaustruct\n    - nlreturn\n"
	quiet := func(name, linters string) gen {
		return golangci("wsl_v5/"+name, Success, "wsl_v5 native read-through v1-config", "",
			"a v1 config with "+linters+" turns on neither exhaustruct_v5, wsl_v5 nor godot, as golangci-lint migrate writes it, so a comment with no period goes unreported",
			".golangci.yml", "output:\n  show-stats: true\nlinters:\n  "+linters+"\n", "a.go", strings.Replace(src, "// F returns a T with one field set.", "// F returns a T with one field set", 1))
	}
	return []gen{quiet("v1-presets-skip-v2-only", "presets: [sql]"), quiet("v1-fast-skips-v2-only", "fast: true"), golangci("wsl_v5/v1-enable-all-exhaustruct-same-line", Finding, "wsl_v5 native read-through v1-config", "",
		"a v1 config with enable-all: exhaustruct_v5 runs as after golangci-lint migrate, and its finding is the one uniq-by-line keeps over wsl_v5's on the line",
		".golangci.yml", cfg, "a.go", src)}
}
