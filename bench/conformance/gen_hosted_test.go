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
		{"goprintffuncname", []hostedCase{{"log", "import \"fmt\"\n\nfunc Log(format string, args ...any) { fmt.Printf(format, args...) }\n", "a printf-like function not ending in f"}}, []hostedCase{{"logf", "import \"fmt\"\n\nfunc Logf(format string, args ...any) { fmt.Printf(format, args...) }\n", "a printf-like function ending in f"}}},
		{"nilerr", []hostedCase{{"return-nil", "func g() error { return nil }\n\nfunc F() error {\n\tif err := g(); err != nil {\n\t\treturn nil\n\t}\n\treturn nil\n}\n", "nil returned when the error is not nil"}}, []hostedCase{{"return-err", "func g() error { return nil }\n\nfunc F() error {\n\tif err := g(); err != nil {\n\t\treturn err\n\t}\n\treturn nil\n}\n", "the error returned"}}},
		{"nosprintfhostport", []hostedCase{{"url", "import \"fmt\"\n\nfunc F(h string, p int) string { return fmt.Sprintf(\"http://%s:%d/x\", h, p) }\n", "a URL built with Sprintf"}}, []hostedCase{{"join", "import (\n\t\"net\"\n\t\"strconv\"\n)\n\nfunc F(h string, p int) string { return net.JoinHostPort(h, strconv.Itoa(p)) }\n", "net.JoinHostPort"}}},
		{"bodyclose", []hostedCase{{"unclosed", "import \"net/http\"\n\nfunc F() {\n\tresp, err := http.Get(\"http://x\")\n\tif err != nil {\n\t\treturn\n\t}\n\t_ = resp.StatusCode\n}\n", "a response body never closed"}}, []hostedCase{{"closed", "import \"net/http\"\n\nfunc F() {\n\tresp, err := http.Get(\"http://x\")\n\tif err != nil {\n\t\treturn\n\t}\n\tdefer resp.Body.Close()\n}\n", "a deferred close"}}},
		{"unconvert", []hostedCase{{"int", "func F(n int) int { return int(n) }\n", "an int converted to int"}, {"string", "func F(s string) string { return string(s) }\n", "a string converted to string"}}, []hostedCase{{"needed", "func F(n int32) int64 { return int64(n) }\n", "a widening conversion"}}},
		{"unparam", []hostedCase{{"always-same", "func f(a, b int) int {\n\tc := a * 2\n\tc++\n\treturn c\n}\n\n// F calls f.\nfunc F() int { return f(1, 2) + f(3, 2) }\n", "a parameter that is never used"}}, []hostedCase{{"exported", "// F ignores b.\nfunc F(a, b int) int { return a }\n", "an exported function, not checked by default"}}},
		{"misspell", []hostedCase{{"comment", "// F is definately wrong.\nfunc F() {}\n", "a misspelling in a comment"}, {"string", "var s = \"recieve\"\n", "a misspelling in a string"}, {"two", "// occured and seperate\nvar x = 1\n", "two misspellings on one line"}}, []hostedCase{{"right", "// F is definitely right.\nfunc F() {}\n", "correct words"}}},
		{"wastedassign", []hostedCase{{"reassigned", "func F() int {\n\tx := 1\n\tx = 2\n\treturn x\n}\n", "a value reassigned before use"}}, []hostedCase{{"used", "func F() int {\n\tx := 1\n\tx += 2\n\treturn x\n}\n", "each value used"}}},
	} {
		for _, c := range l.find {
			out = append(out, hosted(l.linter, c.name, Finding, c.summary, "a.go", "package m\n\n"+c.src))
		}
		for _, c := range l.clean {
			out = append(out, hosted(l.linter, "clean-"+c.name, Success, c.summary, "a.go", "package m\n\n"+c.src))
		}
		if len(l.find) > 0 {
			c := l.find[0]
			out = append(out,
				hosted(l.linter, "test-"+c.name, Finding, c.summary+" in a test file", "a.go", "package m\n", "a_test.go", "package m\n\n"+c.src),
				hosted(l.linter, "nested-"+c.name, Finding, c.summary+" in a nested package", "a.go", "package m\n", "internal/x/x.go", "package x\n\n"+c.src),
			)
		}
	}
	return out
}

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
