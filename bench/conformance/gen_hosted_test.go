package conformance

type hostedCase struct{ name, src, summary string }

func hosted(linter, name, category, summary string, files ...string) gen {
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + linter + "]\n"
	g := golangci(linter+"/"+name, category, linter+" hosted", "", summary, append([]string{".golangci.yml", cfg}, files...)...)
	g.args = "-rules none -typed " + linter
	return g
}

func hostedScenarios() []gen {
	var out []gen
	for _, l := range []struct {
		linter      string
		find, clean []hostedCase
	}{
		{"errcheck", errcheckFindings, errcheckClean},
		{"ineffassign", ineffassignFindings, ineffassignClean},
		{"unused", unusedFindings, unusedClean},
		{"asciicheck", []hostedCase{{"var", "var café = 1\n\nvar _ = café\n", "a non-ASCII variable name"}, {"func", "func naïve() {}\n\nvar _ = naïve\n", "a non-ASCII function name"}}, []hostedCase{{"ascii", "var cafe = 1\n\nvar _ = cafe\n", "ASCII names"}, {"string", "var s = \"café\"\n", "non-ASCII text in a string"}}},
		{"containedctx", []hostedCase{{"field", "import \"context\"\n\ntype S struct{ ctx context.Context }\n\nvar _ = S{}\n", "a struct with a context field"}}, []hostedCase{{"param", "import \"context\"\n\nfunc F(ctx context.Context) { _ = ctx }\n", "a context parameter"}}},
		{"durationcheck", []hostedCase{{"product", "import \"time\"\n\nfunc F(d time.Duration) time.Duration { return d * time.Second }\n", "two durations multiplied"}}, []hostedCase{{"const", "import \"time\"\n\nfunc F() time.Duration { return 5 * time.Second }\n", "a constant times a duration"}}},
		{"errname", []hostedCase{{"type", "type parseFailure struct{}\n\nfunc (parseFailure) Error() string { return \"\" }\n", "an error type not named xxxError"}, {"sentinel", "import \"errors\"\n\nvar Bad = errors.New(\"bad\")\n", "a sentinel error not named ErrXxx"}}, []hostedCase{{"good", "import \"errors\"\n\nvar ErrBad = errors.New(\"bad\")\n\ntype badError struct{}\n\nfunc (badError) Error() string { return \"\" }\n", "well-named errors"}}},
		{"gochecksumtype", []hostedCase{{"missing", "//sumtype:decl\ntype T interface{ sealed() }\n\ntype A struct{}\n\nfunc (A) sealed() {}\n\ntype B struct{}\n\nfunc (B) sealed() {}\n\nfunc F(v T) {\n\tswitch v.(type) {\n\tcase A:\n\t}\n}\n", "a type switch missing a variant of a sum type"}}, []hostedCase{{"exhaustive", "//sumtype:decl\ntype T interface{ sealed() }\n\ntype A struct{}\n\nfunc (A) sealed() {}\n\nfunc F(v T) {\n\tswitch v.(type) {\n\tcase A:\n\t}\n}\n", "a type switch naming every variant"}}},
		{"godoclint", []hostedCase{{"deprecated", "// F is old.\n//\n// deprecated: use G.\nfunc F() {}\n", "a deprecation note in the wrong form"}}, []hostedCase{{"good", "// F is fine.\nfunc F() {}\n", "a well-formed doc comment"}}},
		{"iotamixing", []hostedCase{{"mixed", "const (\n\tA = iota\n\tB = \"x\"\n)\n", "an iota block that also holds a value"}}, []hostedCase{{"pure", "const (\n\tA = iota\n\tB\n)\n", "an iota block of iotas only"}}},
		{"goprintffuncname", []hostedCase{{"log", "import \"fmt\"\n\nfunc Log(format string, args ...any) { fmt.Printf(format, args...) }\n", "a printf-like function not ending in f"}}, []hostedCase{{"logf", "import \"fmt\"\n\nfunc Logf(format string, args ...any) { fmt.Printf(format, args...) }\n", "a printf-like function ending in f"}}},
		{"iface", []hostedCase{{"identical", "type A interface{ M() }\n\ntype B interface{ M() }\n", "two interfaces with identical methods"}}, []hostedCase{{"distinct", "type A interface{ M() }\n\ntype B interface{ N() }\n", "interfaces with different methods"}}},
		{"nilerr", []hostedCase{{"return-nil", "func g() error { return nil }\n\nfunc F() error {\n\tif err := g(); err != nil {\n\t\treturn nil\n\t}\n\treturn nil\n}\n", "nil returned when the error is not nil"}}, []hostedCase{{"return-err", "func g() error { return nil }\n\nfunc F() error {\n\tif err := g(); err != nil {\n\t\treturn err\n\t}\n\treturn nil\n}\n", "the error returned"}}},
		{"nosprintfhostport", []hostedCase{{"url", "import \"fmt\"\n\nfunc F(h string, p int) string { return fmt.Sprintf(\"http://%s:%d/x\", h, p) }\n", "a URL built with Sprintf"}}, []hostedCase{{"join", "import (\n\t\"net\"\n\t\"strconv\"\n)\n\nfunc F(h string, p int) string { return net.JoinHostPort(h, strconv.Itoa(p)) }\n", "net.JoinHostPort"}}},
		{"bodyclose", []hostedCase{{"unclosed", "import \"net/http\"\n\nfunc F() {\n\tresp, err := http.Get(\"http://x\")\n\tif err != nil {\n\t\treturn\n\t}\n\t_ = resp.StatusCode\n}\n", "a response body never closed"}}, []hostedCase{{"closed", "import \"net/http\"\n\nfunc F() {\n\tresp, err := http.Get(\"http://x\")\n\tif err != nil {\n\t\treturn\n\t}\n\tdefer resp.Body.Close()\n}\n", "a deferred close"}}},
		{"unconvert", []hostedCase{{"int", "func F(n int) int { return int(n) }\n", "an int converted to int"}, {"string", "func F(s string) string { return string(s) }\n", "a string converted to string"}}, []hostedCase{{"needed", "func F(n int32) int64 { return int64(n) }\n", "a widening conversion"}}},
		{"unparam", []hostedCase{{"always-same", "func f(a, b int) int {\n\tc := a * 2\n\tc++\n\treturn c\n}\n\n// F calls f.\nfunc F() int { return f(1, 2) + f(3, 2) }\n", "a parameter that is never used"}}, []hostedCase{{"exported", "// F ignores b.\nfunc F(a, b int) int { return a }\n", "an exported function, not checked by default"}}},
		{"loggercheck", []hostedCase{{"odd", "import \"log/slog\"\n\nfunc F() { slog.Info(\"msg\", \"key\") }\n", "a key without a value"}}, []hostedCase{{"pair", "import \"log/slog\"\n\nfunc F() { slog.Info(\"msg\", \"key\", 1) }\n", "every key with a value"}}},
		{"misspell", []hostedCase{{"comment", "// F is definately wrong.\nfunc F() {}\n", "a misspelling in a comment"}, {"string", "var s = \"recieve\"\n", "a misspelling in a string"}, {"two", "// occured and seperate\nvar x = 1\n", "two misspellings on one line"}}, []hostedCase{{"right", "// F is definitely right.\nfunc F() {}\n", "correct words"}}},
		{"promlinter", []hostedCase{{"no-total", promFake + "var _ = prometheus.NewCounter(CounterOpts{Name: \"requests\", Help: \"Requests.\"})\n", "a counter without the _total suffix"}, {"no-help", promFake + "var _ = prometheus.NewCounter(CounterOpts{Name: \"requests_total\"})\n", "a counter without help text"}}, []hostedCase{{"counter", promFake + "var _ = prometheus.NewCounter(CounterOpts{Name: \"requests_total\", Help: \"Requests.\"})\n", "a well named counter"}}},
		{"wastedassign", []hostedCase{{"reassigned", "func F() int {\n\tx := 1\n\tx = 2\n\treturn x\n}\n", "a value reassigned before use"}}, []hostedCase{{"used", "func F() int {\n\tx := 1\n\tx += 2\n\treturn x\n}\n", "each value used"}}},
		{"cyclop", []hostedCase{{"over", "func F(a int) int {\n\tx := 0\n\tif a == 0 {\n\t\tx++\n\t}\n\tif a == 1 {\n\t\tx++\n\t}\n\tif a == 2 {\n\t\tx++\n\t}\n\tif a == 3 {\n\t\tx++\n\t}\n\tif a == 4 {\n\t\tx++\n\t}\n\tif a == 5 {\n\t\tx++\n\t}\n\tif a == 6 {\n\t\tx++\n\t}\n\tif a == 7 {\n\t\tx++\n\t}\n\tif a == 8 {\n\t\tx++\n\t}\n\tif a == 9 {\n\t\tx++\n\t}\n\tif a == 10 {\n\t\tx++\n\t}\n\treturn x\n}\n", "a function above the default cyclomatic complexity"}}, []hostedCase{{"under", "func F(a int) int {\n\tx := 0\n\tif a == 0 {\n\t\tx++\n\t}\n\tif a == 1 {\n\t\tx++\n\t}\n\tif a == 2 {\n\t\tx++\n\t}\n\treturn x\n}\n", "a function below it"}}},
		{"funlen", []hostedCase{{"statements", "func F() int {\n\tx := 0\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\treturn x\n}\n", "a function with more than 40 statements"}}, []hostedCase{{"short", "func F() int {\n\tx := 0\n\tx++\n\tx++\n\tx++\n\tx++\n\tx++\n\treturn x\n}\n", "a short function"}}},
		{"gocognit", []hostedCase{{"deep", "func F(a int) int {\n\tx := 0\n\tif a > 0 {\n\t\tif a > 1 {\n\t\t\tif a > 2 {\n\t\t\t\tif a > 3 {\n\t\t\t\t\tif a > 4 {\n\t\t\t\t\t\tif a > 5 {\n\t\t\t\t\t\t\tif a > 6 {\n\t\t\t\t\t\t\t\tif a > 7 {\n\t\t\t\t\t\t\t\t\tx++\n\t\t\t\t\t\t\t\t}\n\t\t\t\t\t\t\t}\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\treturn x\n}\n", "ifs nested eight deep"}}, []hostedCase{{"shallow", "func F(a int) int {\n\tx := 0\n\tif a > 0 {\n\t\tif a > 1 {\n\t\t\tif a > 2 {\n\t\t\t\tx++\n\t\t\t}\n\t\t}\n\t}\n\treturn x\n}\n", "ifs nested three deep"}}},
		{"interfacebloat", []hostedCase{{"eleven", "type I interface {\n\tM0()\n\tM1()\n\tM2()\n\tM3()\n\tM4()\n\tM5()\n\tM6()\n\tM7()\n\tM8()\n\tM9()\n\tM10()\n}\n", "an interface of eleven methods"}}, []hostedCase{{"ten", "type I interface {\n\tM0()\n\tM1()\n\tM2()\n\tM3()\n\tM4()\n\tM5()\n\tM6()\n\tM7()\n\tM8()\n\tM9()\n}\n", "an interface of ten methods"}}},
		{"maintidx", []hostedCase{{"big", "func F(a, b, c int) int {\n\tx := 0\n\tif a > 0 && b < 1 || c == 0 {\n\t\tx += a*0 + b*2 - c/1\n\t} else {\n\t\tx -= b%5 + a*c\n\t}\n\tif a > 1 && b < 4 || c == 7 {\n\t\tx += a*1 + b*3 - c/2\n\t} else {\n\t\tx -= b%6 + a*c\n\t}\n\tif a > 2 && b < 7 || c == 14 {\n\t\tx += a*2 + b*4 - c/3\n\t} else {\n\t\tx -= b%7 + a*c\n\t}\n\tif a > 3 && b < 10 || c == 21 {\n\t\tx += a*3 + b*5 - c/4\n\t} else {\n\t\tx -= b%8 + a*c\n\t}\n\tif a > 4 && b < 13 || c == 28 {\n\t\tx += a*4 + b*6 - c/5\n\t} else {\n\t\tx -= b%9 + a*c\n\t}\n\tif a > 5 && b < 16 || c == 35 {\n\t\tx += a*5 + b*7 - c/6\n\t} else {\n\t\tx -= b%10 + a*c\n\t}\n\tif a > 6 && b < 19 || c == 42 {\n\t\tx += a*6 + b*8 - c/7\n\t} else {\n\t\tx -= b%11 + a*c\n\t}\n\tif a > 7 && b < 22 || c == 49 {\n\t\tx += a*7 + b*9 - c/8\n\t} else {\n\t\tx -= b%12 + a*c\n\t}\n\tif a > 8 && b < 25 || c == 56 {\n\t\tx += a*8 + b*10 - c/9\n\t} else {\n\t\tx -= b%13 + a*c\n\t}\n\tif a > 9 && b < 28 || c == 63 {\n\t\tx += a*9 + b*11 - c/10\n\t} else {\n\t\tx -= b%14 + a*c\n\t}\n\tif a > 10 && b < 31 || c == 70 {\n\t\tx += a*10 + b*12 - c/11\n\t} else {\n\t\tx -= b%15 + a*c\n\t}\n\tif a > 11 && b < 34 || c == 77 {\n\t\tx += a*11 + b*13 - c/12\n\t} else {\n\t\tx -= b%16 + a*c\n\t}\n\tif a > 12 && b < 37 || c == 84 {\n\t\tx += a*12 + b*14 - c/13\n\t} else {\n\t\tx -= b%17 + a*c\n\t}\n\tif a > 13 && b < 40 || c == 91 {\n\t\tx += a*13 + b*15 - c/14\n\t} else {\n\t\tx -= b%18 + a*c\n\t}\n\tif a > 14 && b < 43 || c == 98 {\n\t\tx += a*14 + b*16 - c/15\n\t} else {\n\t\tx -= b%19 + a*c\n\t}\n\tif a > 15 && b < 46 || c == 105 {\n\t\tx += a*15 + b*17 - c/16\n\t} else {\n\t\tx -= b%20 + a*c\n\t}\n\tif a > 16 && b < 49 || c == 112 {\n\t\tx += a*16 + b*18 - c/17\n\t} else {\n\t\tx -= b%21 + a*c\n\t}\n\tif a > 17 && b < 52 || c == 119 {\n\t\tx += a*17 + b*19 - c/18\n\t} else {\n\t\tx -= b%22 + a*c\n\t}\n\tif a > 18 && b < 55 || c == 126 {\n\t\tx += a*18 + b*20 - c/19\n\t} else {\n\t\tx -= b%23 + a*c\n\t}\n\tif a > 19 && b < 58 || c == 133 {\n\t\tx += a*19 + b*21 - c/20\n\t} else {\n\t\tx -= b%24 + a*c\n\t}\n\tif a > 20 && b < 61 || c == 140 {\n\t\tx += a*20 + b*22 - c/21\n\t} else {\n\t\tx -= b%25 + a*c\n\t}\n\tif a > 21 && b < 64 || c == 147 {\n\t\tx += a*21 + b*23 - c/22\n\t} else {\n\t\tx -= b%26 + a*c\n\t}\n\tif a > 22 && b < 67 || c == 154 {\n\t\tx += a*22 + b*24 - c/23\n\t} else {\n\t\tx -= b%27 + a*c\n\t}\n\tif a > 23 && b < 70 || c == 161 {\n\t\tx += a*23 + b*25 - c/24\n\t} else {\n\t\tx -= b%28 + a*c\n\t}\n\tif a > 24 && b < 73 || c == 168 {\n\t\tx += a*24 + b*26 - c/25\n\t} else {\n\t\tx -= b%29 + a*c\n\t}\n\treturn x\n}\n", "a function with a low maintainability index"}}, []hostedCase{{"tiny", "func F() int { return 1 }\n", "a one-line function"}}},
		{"nestif", []hostedCase{{"nested", "func F(a, b, c, d, e int) int {\n\tx := 0\n\tif a > 0 {\n\t\tif b > 0 {\n\t\t\tif c > 0 {\n\t\t\t\tif d > 0 {\n\t\t\t\t\tif e > 0 {\n\t\t\t\t\t\tx++\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\treturn x\n}\n", "five ifs nested"}}, []hostedCase{{"flat", "func F(a int) int {\n\tx := 0\n\tif a > 0 {\n\t\tx++\n\t}\n\treturn x\n}\n", "one if"}}},
		{"godox", []hostedCase{{"todo", "// TODO: write this.\nfunc F() {}\n", "a TODO comment"}, {"fixme", "func F() {} // FIXME broken\n", "a trailing FIXME comment"}, {"block", "/*\nBUG here\n*/\nfunc F() {}\n", "a BUG line in a block comment"}, {"lower", "// todo later\nfunc F() {}\n", "a lower-case keyword"}}, []hostedCase{{"plain", "// F does a thing.\nfunc F() {}\n", "a comment without a keyword"}, {"suffix", "// TODOS are tracked elsewhere.\nfunc F() {}\n", "a keyword followed by a letter"}}},
		{"nlreturn", []hostedCase{{"return", "func F(x int) int {\n\ty := x\n\treturn y\n}\n", "a return with no blank line before"}, {"continue", "func F(xs []int) {\n\tfor _, x := range xs {\n\t\ty := x\n\t\t_ = y\n\t\tcontinue\n\t}\n}\n", "a continue with no blank line before"}, {"break", "func F(xs []int) {\n\tfor _, x := range xs {\n\t\ty := x\n\t\t_ = y\n\t\tbreak\n\t}\n}\n", "a break with no blank line before"}, {"one-line-body", "func F(x int) int { y := x; return y }\n", "a return on the line of the block start, with block-size unset"}}, []hostedCase{{"spaced", "func F(x int) int {\n\ty := x\n\n\treturn y\n}\n", "a blank line before the return"}, {"alone", "func F(x int) int {\n\treturn x\n}\n", "a return alone in its block"}}},
		{"tagalign", []hostedCase{{"unaligned", "type S struct {\n\tName string `json:\"name\" xml:\"name\"`\n\tAge int `json:\"age\" xml:\"age\"`\n}\n", "tags that are not aligned"}, {"unsorted", "type S struct {\n\tName string `xml:\"n\" json:\"n\"`\n}\n", "tags that are not sorted"}, {"bad-syntax", "type S struct {\n\tName string `json: \"n\"`\n}\n", "a malformed tag"}}, []hostedCase{{"aligned", "type S struct {\n\tName string `json:\"name\" xml:\"name\"`\n\tAge  int    `json:\"age\"  xml:\"age\"`\n}\n", "aligned tags"}, {"untagged", "type S struct {\n\tName string\n\tAge  int\n}\n", "fields without tags"}}},
		{"wsl", []hostedCase{{"cuddled-if", "func F(x int) int {\n\ty := x\n\tz := y + 1\n\tif z > 0 {\n\t\treturn z\n\t}\n\n\treturn 0\n}\n", "two assignments cuddled with an if"}, {"leading", "func F() {\n\n\t_ = 1\n}\n", "a block that starts with a blank line"}, {"return", "func F(x int) int {\n\ty := x\n\t_ = y\n\tz := y\n\t_ = z\n\treturn z\n}\n", "a return cuddled in a long block"}}, []hostedCase{{"spaced", "func F(x int) int {\n\ty := x\n\n\tif y > 0 {\n\t\treturn y\n\t}\n\n\treturn 0\n}\n", "blank lines between the groups"}, {"assign-if", "func F(x int) int {\n\ty := x\n\tif y > 0 {\n\t\treturn y\n\t}\n\n\treturn 0\n}\n", "an if cuddled with the assignment it checks"}}},
	} {
		for _, c := range l.find {
			out = append(out, hosted(l.linter, c.name, Finding, c.summary, "a.go", "package m\n\n"+c.src))
		}
		for _, c := range l.clean {
			out = append(out, hosted(l.linter, "clean-"+c.name, Success, c.summary, "a.go", "package m\n\n"+c.src))
		}
		if len(l.find) > 0 {
			c := l.find[0]
			testName, testCat, testSummary := "test-"+c.name, Finding, c.summary+" in a test file"
			if l.linter == "godoclint" {
				testName, testCat, testSummary = "clean-test-"+c.name, Success, c.summary+" in a test file, reported by neither tool"
			}
			out = append(out,
				hosted(l.linter, testName, testCat, testSummary, "a.go", "package m\n", "a_test.go", "package m\n\n"+c.src),
				hosted(l.linter, "nested-"+c.name, Finding, c.summary+" in a nested package", "a.go", "package m\n", "internal/x/x.go", "package x\n\n"+c.src),
			)
		}
	}
	out = append(out, spancheckScenarios()...)
	out = append(out,
		hosted("testpackage", "internal", Finding, "a test file in the package under test", "a.go", "package m\n", "a_test.go", "package m\n"),
		hosted("testpackage", "clean-external", Success, "a test file in an external test package", "a.go", "package m\n", "a_test.go", "package m_test\n"),
		hosted("testpackage", "nested-internal", Finding, "a test file in the package under test, in a nested package", "a.go", "package m\n", "internal/x/x_test.go", "package x\n"),
	)
	return out
}

const promFake = "type CounterOpts struct{ Name, Help string }\n\ntype prom struct{}\n\nfunc (prom) NewCounter(CounterOpts) int { return 0 }\n\nvar prometheus prom\n\n"

var errcheckFindings = []hostedCase{
	{"func", "import \"os\"\n\nfunc F() { os.Remove(\"x\") }\n", "a dropped error from a package function"},
	{"method", "type C struct{}\n\nfunc (C) Close() error { return nil }\n\nfunc F(c C) { c.Close() }\n", "a dropped error from a method"},
	{"defer", "import \"os\"\n\nfunc F(f *os.File) { defer f.Close() }\n", "a deferred call whose error is dropped"},
	{"go", "import \"os\"\n\nfunc F() { go os.Remove(\"x\") }\n", "a go statement whose error is dropped"},
	{"multi", "import \"os\"\n\nfunc F() { os.Open(\"x\") }\n", "a call with two results, the last an error"},
	{"local", "func g() error { return nil }\n\nfunc F() { g() }\n", "a local function"},
	{"closure", "func F() {\n\tf := func() error { return nil }\n\tf()\n}\n", "a closure value"},
	{"interface", "import \"io\"\n\nfunc F(w io.WriteCloser) { w.Close() }\n", "an interface method"},
	{"json", "import \"encoding/json\"\n\nfunc F(v any) { json.Unmarshal(nil, v) }\n", "json.Unmarshal"},
	{"two", "import \"os\"\n\nfunc F() {\n\tos.Remove(\"a\")\n\tos.Remove(\"b\")\n}\n", "two dropped errors on two lines"},
}

var errcheckClean = []hostedCase{
	{"assigned", "import \"os\"\n\nfunc F() error { return os.Remove(\"x\") }\n", "a returned error"},
	{"blank", "import \"os\"\n\nfunc F() { _ = os.Remove(\"x\") }\n", "an error assigned to blank, not checked by default"},
	{"fmt", "import \"fmt\"\n\nfunc F() { fmt.Println(\"x\") }\n", "fmt.Println, excluded by default"},
	{"buffer", "import \"bytes\"\n\nfunc F(b *bytes.Buffer) { b.WriteString(\"x\") }\n", "bytes.Buffer writes, excluded by default"},
	{"builder", "import \"strings\"\n\nfunc F(b *strings.Builder) { b.WriteString(\"x\") }\n", "strings.Builder writes, excluded by default"},
	{"assert", "func F(v any) { _ = v.(int) }\n", "a type assertion, not checked by default"},
	{"no-error", "func g() int { return 1 }\n\nfunc F() { g() }\n", "a dropped result that is not an error"},
}

var ineffassignFindings = []hostedCase{
	{"overwrite", "func F() int {\n\tx := 1\n\tx = 2\n\treturn x\n}\n", "a value overwritten before it is read"},
	{"unread", "func F() {\n\tx := 1\n\t_ = x\n\tx = 2\n}\n", "a last assignment never read"},
	{"param", "func F(x int) int {\n\tx = 3\n\tx = 4\n\treturn x\n}\n", "a parameter assigned twice"},
	{"branch", "func F(b bool) int {\n\tx := 0\n\tif b {\n\t\tx = 1\n\t}\n\tx = 2\n\treturn x\n}\n", "a value set in a branch and overwritten"},
	{"loop", "func F(n int) int {\n\ts := 0\n\tfor i := 0; i < n; i++ {\n\t\ts = i\n\t}\n\ts = 9\n\treturn s\n}\n", "a loop result overwritten"},
	{"err", "import \"strconv\"\n\nfunc F() int {\n\tn, err := strconv.Atoi(\"1\")\n\tn, err = strconv.Atoi(\"2\")\n\tif err != nil {\n\t\treturn 0\n\t}\n\treturn n\n}\n", "an error overwritten before it is checked"},
}

var ineffassignClean = []hostedCase{
	{"read", "func F() int {\n\tx := 1\n\ty := x\n\tx = 2\n\treturn x + y\n}\n", "each value read"},
	{"closure", "func F() func() int {\n\tx := 1\n\treturn func() int { return x }\n}\n", "a value captured by a closure"},
	{"pointer", "func F() *int {\n\tx := 1\n\treturn &x\n}\n", "a variable whose address escapes"},
	{"defer", "func F() (n int) {\n\tdefer func() { n++ }()\n\tn = 1\n\treturn\n}\n", "a named result read by a defer"},
	{"blank", "func F() {\n\t_ = 1\n}\n", "an assignment to blank"},
}

var unusedFindings = []hostedCase{
	{"func", "func dead() {}\n", "an unused function"},
	{"type", "type gone struct{}\n", "an unused type"},
	{"const", "const quiet = 1\n", "an unused constant"},
	{"var", "var idle = 1\n", "an unused package variable"},
	{"method", "type t struct{}\n\nfunc (t) m() {}\n\n// Use keeps t.\nfunc Use() t { return t{} }\n", "an unused method of a used type"},
	{"field", "type t struct{ a, b int }\n\n// Use keeps t.\nfunc Use() int { return t{}.a }\n", "an unused field"},
	{"chain", "func a() { b() }\n\nfunc b() {}\n", "functions used only by an unused function"},
}

var unusedClean = []hostedCase{
	{"exported", "// F is exported.\nfunc F() {}\n", "an exported function"},
	{"called", "func g() {}\n\n// F calls g.\nfunc F() { g() }\n", "a function called from an exported one"},
	{"param", "// F ignores p.\nfunc F(p int) {}\n", "an unused parameter"},
	{"init-use", "var used = 1\n\n// F reads used.\nfunc F() int { return used }\n", "a variable read by an exported function"},
	{"blank-var", "var _ = g\n\nfunc g() {}\n", "a function kept by a blank variable"},
}
