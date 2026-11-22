package fork

import (
	"bytes"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
)

const goMode = goparser.ParseComments | goparser.SkipObjectResolution

type verdict int

const (
	same verdict = iota
	declined
	bodyError
)

func reference(src []byte) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	f, err := goparser.ParseFile(fset, "a.go", src, goMode)
	return fset, f, err
}

func strip(f *ast.File) {
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			fn.Body.List = nil
		}
	}
}

func dump(fset *token.FileSet, f *ast.File) string {
	var b bytes.Buffer
	if err := ast.Fprint(&b, nil, f, nil); err != nil {
		return err.Error()
	}
	return b.String()
}

func firstDiff(a, b string) string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(la), len(lb)) {
		if la[i] != lb[i] {
			return fmt.Sprintf("line %d:\n  want %s\n  got  %s", i+1, la[i], lb[i])
		}
	}
	return fmt.Sprintf("lengths %d and %d", len(la), len(lb))
}

func sameTree(wantSet *token.FileSet, want *ast.File, gotSet *token.FileSet, got *ast.File) error {
	if !reflect.DeepEqual(want, got) {
		return fmt.Errorf("trees differ at %s", firstDiff(dump(wantSet, want), dump(gotSet, got)))
	}
	return sameLines(wantSet, want, gotSet, got)
}

func sameLines(wantSet *token.FileSet, want *ast.File, gotSet *token.FileSet, got *ast.File) error {
	wl, gl := wantSet.File(want.FileStart).Lines(), gotSet.File(got.FileStart).Lines()
	if !slices.Equal(wl, gl) {
		return fmt.Errorf("line tables differ: %d and %d lines", len(wl), len(gl))
	}
	return nil
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func check(src []byte) (verdict, error) {
	wantSet, want, werr := reference(src)
	var q Parser
	gotSet := token.NewFileSet()
	got, ok, gerr := q.ParseFile(gotSet, "a.go", src, ParseComments)
	if !ok {
		return declined, nil
	}
	if errText(werr) != errText(gerr) {
		return same, fmt.Errorf("full: errors differ\n  want %v\n  got  %v", werr, gerr)
	}
	if !reflect.DeepEqual(want, got) {
		return same, fmt.Errorf("full: trees differ at %s", firstDiff(dump(wantSet, want), dump(gotSet, got)))
	}
	if werr == nil {
		if err := sameLines(wantSet, want, gotSet, got); err != nil {
			return same, fmt.Errorf("full: %w", err)
		}
	}
	skipSet := token.NewFileSet()
	skipped, _, serr := q.ParseFile(skipSet, "a.go", src, ParseComments|SkipBodies)
	if werr != nil {
		if errText(werr) == errText(serr) {
			return same, nil
		}
		if inBody(skipSet, skipped, werr) {
			return bodyError, nil
		}
		if first(werr) == first(serr) {
			return bodyError, nil
		}
		return same, fmt.Errorf("skip: first errors differ outside a body\n  want %v\n  got  %v", werr, serr)
	}
	if serr != nil {
		return same, fmt.Errorf("skip: unexpected error %v", serr)
	}
	_, stripped, _ := reference(src)
	strip(stripped)
	if err := sameTree(wantSet, stripped, skipSet, skipped); err != nil {
		return same, fmt.Errorf("skip: %w", err)
	}
	for _, d := range skipped.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			if err := q.Body(skipped, fn); err != nil {
				return same, fmt.Errorf("body %s: %w", fn.Name.Name, err)
			}
		}
	}
	if err := sameTree(wantSet, want, skipSet, skipped); err != nil {
		return same, fmt.Errorf("on-demand bodies: %w", err)
	}
	return same, nil
}

func first(err error) string {
	if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
		return list[0].Error()
	}
	return errText(err)
}

func inBody(fset *token.FileSet, f *ast.File, err error) bool {
	list, ok := err.(scanner.ErrorList)
	if !ok || len(list) == 0 {
		return false
	}
	first := list[0].Pos
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			lb, rb := fset.Position(fn.Body.Lbrace), fset.Position(fn.Body.Rbrace)
			if first.Offset > lb.Offset && (first.Offset <= rb.Offset || !fn.Body.Rbrace.IsValid()) {
				return true
			}
		}
	}
	return false
}

func at(fset *token.FileSet, p token.Pos) string {
	pos := fset.Position(p)
	return fmt.Sprintf("%d:%d", pos.Line, pos.Column)
}

func shell(fset *token.FileSet, f *ast.File) []string {
	var out []string
	ast.Inspect(f, func(m ast.Node) bool {
		if m != nil {
			out = append(out, fmt.Sprintf("%T %s %s", m, at(fset, m.Pos()), at(fset, m.End())))
		}
		return true
	})
	for _, g := range f.Comments {
		for _, c := range g.List {
			out = append(out, fmt.Sprintf("%s %q", at(fset, c.Pos()), c.Text))
		}
		out = append(out, fmt.Sprintf("group %s %s", at(fset, g.Pos()), at(fset, g.End())))
	}
	return out
}

func matchesShallow(src []byte) error {
	var sp shallow.Parser
	sset := token.NewFileSet()
	sf, isShallow, serr := sp.Parse(sset, "a.go", src, func(*ast.File) port.Need { return port.Need{} })
	if serr != nil {
		return nil
	}
	if !isShallow {
		strip(sf)
	}
	var q Parser
	fset := token.NewFileSet()
	f, _, err := q.Parse(fset, "a.go", src, ParseComments|SkipBodies)
	if err != nil {
		return fmt.Errorf("shallow parsed, fork failed: %w", err)
	}
	strip(f)
	if a, b := shell(sset, sf), shell(fset, f); !slices.Equal(a, b) {
		for i := range min(len(a), len(b)) {
			if a[i] != b[i] {
				return fmt.Errorf("shallow tree differs at %d: %s vs %s", i, a[i], b[i])
			}
		}
		return fmt.Errorf("shallow tree length %d vs %d", len(a), len(b))
	}
	return nil
}

var unformatted = map[string]string{
	"semicolons":  "package p\n\nfunc F() { x := 1; /* a */ y := 2; // b\n\t_, _ = x, y }\n",
	"joinedblock": "package p\n\nfunc F() {\n\tx := 1 /* a\n\tb */ y := 2\n\t/* c */\n}\n",
	"packed":      "package p\nfunc F(){x:=1/*a*/;_=x//b\n}\nfunc G(){}//c\n",
	"doc in body": "package p\n\nfunc F() {\n\t// lead\n\tvar x int // line\n\t_ = x\n}\n\n// G doc\nfunc G() {} // after\n",
	"build":       "//go:build linux && go1.22\n\npackage p\n\nfunc F() {}\n",
	"raw cr":      "package p\n\nvar s = `a\r\nb`\n\nfunc F() { _ = `c\r\nd` /* e\r\n*/ }\n",
	"body error":  "package p\n\nfunc F() {\n\tx := \n}\n",
	"no close":    "package p\n\nfunc F() {\n\tg()\n",
	"bom":         "\ufeffpackage p\n\nfunc F() { g() }\n",
	"generic":     "package p\n\nfunc F[T any, U ~[]T](x T) (y U) { return }\n\ntype S[T any] struct{ f func() T }\n",
	"literals":    "package p\n\nimport \"fmt\"\n\nvar x = 1.5e3 + 0x1p-2 + 2i + 'a' + 0o7 + 1_000\n\nfunc F() { fmt.Println(\"a\\tb\") }\n",
}

func sources(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := filepath.Glob("../../../lint/golang/shallow/testdata/*.go")
	if err != nil || len(files) < 20 {
		t.Fatalf("shallow fixtures: %d, %v", len(files), err)
	}
	out := map[string][]byte{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(f)] = b
	}
	for name, src := range unformatted {
		out[name] = []byte(src)
	}
	for name, src := range out {
		out[name+" CRLF"] = bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n"))
	}
	return out
}

func TestForkMatchesGoParser(t *testing.T) {
	for name, src := range sources(t) {
		t.Run(name, func(t *testing.T) {
			if _, err := check(src); err != nil {
				t.Error(err)
			}
			if err := matchesShallow(src); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestForkDeclinesLineDirectivesAndLexicalErrors(t *testing.T) {
	for _, src := range []string{
		"package p\n\n//line x.go:10\nfunc F() {}\n",
		"package p\n\nfunc F() {\n\ts := \"a\n}\n",
	} {
		var q Parser
		if _, ok, _ := q.ParseFile(token.NewFileSet(), "a.go", []byte(src), ParseComments); ok {
			t.Errorf("%q: the fork parsed it, want a decline", src)
		}
	}
}

func TestEveryFileOfTheRepository(t *testing.T) {
	var n int
	err := filepath.WalkDir("../../..", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		n++
		if _, err := check(src); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		return nil
	})
	if err != nil || n < 100 {
		t.Fatalf("walked %d files: %v", n, err)
	}
}

func TestCorpora(t *testing.T) {
	root := os.Getenv("VX_PARSE_CORPUS")
	if root == "" {
		t.Skip("set VX_PARSE_CORPUS to a directory holding prometheus, kubernetes and cobra")
	}
	for _, name := range []string{"cobra", "prometheus", "kubernetes"} {
		t.Run(name, func(t *testing.T) {
			counts := map[verdict]int{}
			files, bad, shallowBad := 0, 0, 0
			err := filepath.WalkDir(filepath.Join(root, name), func(path string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
					return err
				}
				src, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				files++
				v, cerr := check(src)
				counts[v]++
				if cerr != nil {
					bad++
					if bad <= 10 {
						t.Errorf("%s: %v", path, cerr)
					}
				}
				if serr := matchesShallow(src); serr != nil {
					shallowBad++
					if shallowBad <= 10 {
						t.Errorf("%s: %v", path, serr)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: files=%d identical=%d declined=%d body-error-not-reported=%d mismatching=%d shallow-mismatching=%d",
				name, files, counts[same]-bad, counts[declined], counts[bodyError], bad, shallowBad)
		})
	}
}

func FuzzFork(f *testing.F) {
	files, _ := filepath.Glob("../../../lint/golang/shallow/testdata/*.go")
	for _, p := range files {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(b)
		}
	}
	for _, src := range unformatted {
		f.Add([]byte(src))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		if _, err := check(src); err != nil {
			t.Fatal(err)
		}
	})
}
