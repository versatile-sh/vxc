package maxlinelength_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules/maxlinelength"
)

const fixtureRoot = "testdata/src/example.com/m"

var wantPattern = regexp.MustCompile("`([^`]*)`")

func check(tb testing.TB, r maxlinelength.Rule, name string, src []byte) []port.Finding {
	tb.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		tb.Fatalf("parse %s: %v", name, err)
	}
	var out []port.Finding
	r.Check(port.File{AST: f, Src: src, Path: name}, func(pos token.Pos, format string, args ...any) {
		out = append(out, port.Finding{Pos: fset.Position(pos), Rule: maxlinelength.Name, Message: fmt.Sprintf(format, args...)})
	})
	return out
}

func TestRuleMatchesTheWantAnnotations(t *testing.T) {
	names, _ := filepath.Glob(filepath.Join(fixtureRoot, "*.go"))
	if len(names) == 0 {
		t.Fatal("no fixtures")
	}
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		want := map[int][]*regexp.Regexp{}
		for i, line := range strings.Split(string(src), "\n") {
			if _, spec, ok := strings.Cut(line, "// want "); ok {
				for _, m := range wantPattern.FindAllStringSubmatch(spec, -1) {
					want[i+1] = append(want[i+1], regexp.MustCompile(m[1]))
				}
			}
		}
		for _, f := range check(t, maxlinelength.Rule{}, name, src) {
			res := want[f.Pos.Line]
			if len(res) == 0 || !res[0].MatchString(f.Message) || f.Pos.Column != 1 {
				t.Errorf("unexpected finding %s", f)
				continue
			}
			want[f.Pos.Line] = res[1:]
		}
		for line, rest := range want {
			for _, re := range rest {
				t.Errorf("%s:%d: missing finding matching %q", name, line, re)
			}
		}
	}
}

func ptr(n int64) *int64 { return &n }

func TestConfigure(t *testing.T) {
	if _, err := (maxlinelength.Rule{}).Configure(maxlinelength.Options{TabWidth: ptr(-1)}); err == nil {
		t.Fatal("a negative tab-width must be rejected")
	}
	src := []byte("package m\n\n\tvar xy = 1\n")
	for _, c := range []struct {
		o    maxlinelength.Options
		want []string
	}{
		{maxlinelength.Options{LineLength: ptr(10)}, []string{"The line is 11 characters long, which exceeds the maximum of 10 characters."}},
		{maxlinelength.Options{LineLength: ptr(10), TabWidth: ptr(0)}, nil},
		{maxlinelength.Options{LineLength: ptr(math.MinInt64)}, []string{"The line is 9 characters long, which exceeds the maximum of -9223372036854775808 characters.", "The line is 0 characters long, which exceeds the maximum of -9223372036854775808 characters.", "The line is 11 characters long, which exceeds the maximum of -9223372036854775808 characters."}},
	} {
		r, err := maxlinelength.Rule{}.Configure(c.o)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range check(t, r, "a.go", src) {
			got = append(got, f.Message)
		}
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Errorf("%+v: got %q, want %q", c.o, got, c.want)
		}
	}
}

func TestRefuse(t *testing.T) {
	long := strings.Repeat("x", maxlinelength.ScanLimit)
	short, _ := maxlinelength.Rule{}.Configure(maxlinelength.Options{LineLength: ptr(50)})
	wide, _ := maxlinelength.Rule{}.Configure(maxlinelength.Options{LineLength: ptr(maxlinelength.ScanLimit)})
	for _, c := range []struct {
		name string
		r    maxlinelength.Rule
		src  string
		fail bool
	}{
		{"fits", wide, "package m\n// " + long[:maxlinelength.ScanLimit-4] + "\n", false},
		{"first line", short, "// " + long + "\npackage m\n", true},
		{"later line below the limit", short, "package m\n// " + long + "\n", false},
		{"later line at the limit", wide, "package m\n// " + long + "\n", true},
	} {
		err := c.r.Refuse(port.File{Path: "a.go", Src: []byte(c.src)})
		if (err != nil) != c.fail {
			t.Errorf("%s: Refuse = %v, want failure %v", c.name, err, c.fail)
		}
	}
}

func FuzzRule(f *testing.F) {
	names, _ := filepath.Glob(filepath.Join(fixtureRoot, "*.go"))
	for _, name := range names {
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
		maxlinelength.Rule{}.Check(port.File{AST: file, Src: src}, func(pos token.Pos, _ string, _ ...any) {
			if !pos.IsValid() || fset.Position(pos).Column != 1 {
				t.Fatalf("finding at %v, want column 1 of a line", fset.Position(pos))
			}
		})
	})
}
