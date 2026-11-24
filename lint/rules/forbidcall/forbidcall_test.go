package forbidcall_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules/forbidcall"
)

const (
	fixtureRoot = "testdata/src/example.com/m"
	modulePath  = "example.com/m"
)

var wantPattern = regexp.MustCompile("`([^`]*)`")

type lineKey struct {
	file string
	line int
}

func check(tb testing.TB, fset *token.FileSet, name string, src []byte) []port.Finding {
	tb.Helper()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		tb.Fatalf("parse %s: %v", name, err)
	}
	rel, err := filepath.Rel(fixtureRoot, filepath.Dir(name))
	if err != nil {
		tb.Fatal(err)
	}
	pkg := modulePath
	if rel != "." {
		pkg += "/" + filepath.ToSlash(rel)
	}
	var out []port.Finding
	in := port.File{AST: f, Src: src, Test: strings.HasSuffix(name, "_test.go"), Path: name, PkgPath: pkg, Rel: strings.TrimPrefix(strings.TrimPrefix(pkg, modulePath), "/"), Module: modulePath}
	forbidcall.Rule{}.Check(in, func(pos token.Pos, format string, args ...any) {
		out = append(out, port.Finding{Pos: fset.Position(pos), Rule: forbidcall.Name, Message: fmt.Sprintf(format, args...)})
	})
	return out
}

func fixtures(tb testing.TB) []string {
	tb.Helper()
	var names []string
	err := filepath.WalkDir(fixtureRoot, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			names = append(names, p)
		}
		return err
	})
	if err != nil || len(names) == 0 {
		tb.Fatalf("no fixtures: %v", err)
	}
	return names
}

func TestRuleMatchesTheWantAnnotations(t *testing.T) {
	for _, name := range fixtures(t) {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		want := map[lineKey][]*regexp.Regexp{}
		for i, line := range strings.Split(string(src), "\n") {
			_, spec, ok := strings.Cut(line, "// want ")
			if !ok {
				continue
			}
			for _, m := range wantPattern.FindAllStringSubmatch(spec, -1) {
				k := lineKey{name, i + 1}
				want[k] = append(want[k], regexp.MustCompile(m[1]))
			}
		}
		for _, f := range check(t, token.NewFileSet(), name, src) {
			k := lineKey{name, f.Pos.Line}
			idx := matchIndex(want[k], f.Message)
			if idx < 0 {
				t.Errorf("unexpected finding %s", f)
				continue
			}
			want[k] = append(want[k][:idx], want[k][idx+1:]...)
		}
		for k, rest := range want {
			for _, re := range rest {
				t.Errorf("%s:%d: missing finding matching %q", k.file, k.line, re)
			}
		}
	}
}

func matchIndex(res []*regexp.Regexp, msg string) int {
	for i, re := range res {
		if re.MatchString(msg) {
			return i
		}
	}
	return -1
}

func FuzzRule(f *testing.F) {
	for _, name := range fixtures(f) {
		src, err := os.ReadFile(name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "f.go", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return
		}
		forbidcall.Rule{}.Check(port.File{AST: file, Src: src}, func(pos token.Pos, _ string, _ ...any) {
			if !pos.IsValid() {
				t.Fatalf("finding at an invalid position")
			}
		})
	})
}

func TestPatternWithoutMessageNamesThePattern(t *testing.T) {
	rule, err := forbidcall.Rule{}.Configure(forbidcall.Options{Patterns: []forbidcall.Pattern{{Match: `^strings\.Title$`}}})
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	src := []byte("package m\n\nimport \"strings\"\n\nvar _ = strings.Title(\"x\")\n")
	f, err := parser.ParseFile(fset, "a.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	rule.Check(port.File{AST: f, Src: src, Path: "a.go", PkgPath: modulePath, Module: modulePath}, func(_ token.Pos, format string, args ...any) {
		got = append(got, fmt.Sprintf(format, args...))
	})
	if want := "use of `strings.Title` forbidden by pattern `^strings\\.Title$`"; len(got) != 1 || got[0] != want {
		t.Errorf("findings = %q, want [%q], the text of forbidigo", got, want)
	}
}

func TestPatternCommentIsTheMessage(t *testing.T) {
	rule, err := forbidcall.Rule{}.Configure(forbidcall.Options{Patterns: []forbidcall.Pattern{{Match: `^time\.Sleep(# no sleeping!)?$`}}})
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	src := []byte("package m\n\nimport \"time\"\n\nfunc _() { time.Sleep(1) }\n")
	f, err := parser.ParseFile(fset, "a.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	rule.Check(port.File{AST: f, Src: src, Path: "a.go", PkgPath: modulePath, Module: modulePath}, func(_ token.Pos, format string, args ...any) {
		got = append(got, fmt.Sprintf(format, args...))
	})
	if want := "use of `time.Sleep` forbidden because \"no sleeping!\""; len(got) != 1 || got[0] != want {
		t.Errorf("findings = %q, want [%q], the text of forbidigo", got, want)
	}
}

func TestDeclaredNameShadowsTheImport(t *testing.T) {
	src := []byte("package m\n\nimport \"fmt\"\n\ntype p struct{}\n\nfunc (p) Println() {}\n\nfunc F() {\n\tfmt := p{}\n\tfmt.Println()\n}\n\nfunc G(fmt p) { fmt.Println() }\n\nfunc H() { fmt.Println() }\n")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	forbidcall.Rule{}.Check(port.File{AST: f, Src: src, Path: "a.go", PkgPath: modulePath, Module: modulePath}, func(pos token.Pos, _ string, _ ...any) {
		lines = append(lines, fset.Position(pos).Line)
	})
	if len(lines) != 1 || lines[0] != 16 {
		t.Errorf("findings at lines %v, want only the unshadowed call at 16", lines)
	}
}

func TestTestsSettingDecidesWhetherTestFilesAreChecked(t *testing.T) {
	off := false
	for _, c := range []struct {
		name string
		o    forbidcall.Options
		want int
	}{
		{"own patterns check tests", forbidcall.Options{Patterns: []forbidcall.Pattern{{Match: `^strings\.`}}}, 1},
		{"tests false", forbidcall.Options{Patterns: []forbidcall.Pattern{{Match: `^strings\.`}}, Tests: &off}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			rule, err := forbidcall.Rule{}.Configure(c.o)
			if err != nil {
				t.Fatal(err)
			}
			src := []byte("package m\n\nimport \"strings\"\n\nvar _ = strings.ToUpper(\"x\")\n")
			f, err := parser.ParseFile(token.NewFileSet(), "a_test.go", src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			rule.Check(port.File{AST: f, Src: src, Path: "a_test.go", Test: true, PkgPath: modulePath, Module: modulePath}, func(token.Pos, string, ...any) { n++ })
			if n != c.want {
				t.Errorf("findings = %d, want %d", n, c.want)
			}
		})
	}
}

func TestGodocExamplesAreSkippedAsForbidigoDoes(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      int
	}{
		{"example function", "package m\n\nimport \"fmt\"\n\nfunc TestX(t *testing.T) {}\n\nfunc ExampleF() { fmt.Println(1) }\n", 0},
		{"test function", "package m\n\nimport \"fmt\"\n\nfunc TestX() { fmt.Println(1) }\n\nfunc ExampleF() {}\n", 1},
		{"method named Example", "package m\n\nimport \"fmt\"\n\ntype T struct{}\n\nfunc (T) ExampleF() { fmt.Println(1) }\n\nfunc TestX() {}\n", 1},
		{"whole file example", "package m\n\nimport \"fmt\"\n\nvar v = fmt.Sprint(1)\n\nfunc helper() { fmt.Println(v) }\n\nfunc Example() { helper() }\n", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := []byte(c.src)
			f, err := parser.ParseFile(token.NewFileSet(), "a_test.go", src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			forbidcall.Rule{}.Check(port.File{AST: f, Src: src, Path: "a_test.go", Test: true, PkgPath: modulePath, Module: modulePath}, func(token.Pos, string, ...any) { n++ })
			if n != c.want {
				t.Errorf("findings = %d, want %d", n, c.want)
			}
		})
	}
}
