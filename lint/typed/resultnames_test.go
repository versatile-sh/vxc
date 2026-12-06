package typed_test

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestWrapcheckPrintsTheCompilersResultNamesOfARangeFuncReturn(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n")
	writeFile(t, filepath.Join(dir, "dep", "go.mod"), "module example.com/dep\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "dep", "dep.go"), `package dep

import "errors"

var errBad = errors.New("bad")

func Find(seq func(func(int) bool)) error {
	for x := range seq {
		if x > 0 {
			return errBad
		}
	}
	return nil
}

func Named(seq func(func(int) bool)) (err error) {
	for x := range seq {
		if x > 0 {
			return errBad
		}
	}
	return nil
}

func Slice() error {
	for _, x := range []int{1} {
		if x > 0 {
			return errBad
		}
	}
	return nil
}

func Literal(seq func(func(int) bool)) error {
	_ = func() error {
		for x := range seq {
			if x > 0 {
				return errBad
			}
		}
		return nil
	}
	return errBad
}

type T struct{}

func (T) Find(seq func(func(int) bool)) (int, error) {
	for x := range seq {
		return x, errBad
	}
	return 0, nil
}
`)
	writeFile(t, filepath.Join(dir, "a.go"), `package m

import (
	"net/http"

	"example.com/dep"
)

func A(seq func(func(int) bool)) error { return dep.Find(seq) }

func B(seq func(func(int) bool)) error { return dep.Named(seq) }

func C() error { return dep.Slice() }

func D(seq func(func(int) bool)) error { return dep.Literal(seq) }

func E(seq func(func(int) bool)) (int, error) { return dep.T{}.Find(seq) }

func F(s string) ([]*http.Cookie, error) { return http.ParseCookie(s) }
`)
	want := []string{
		"a.go:9: wrapcheck: error returned from external package is unwrapped: sig: func example.com/dep.Find(seq func(func(int) bool)) (#rv1 error)",
		"a.go:11: wrapcheck: error returned from external package is unwrapped: sig: func example.com/dep.Named(seq func(func(int) bool)) (err error)",
		"a.go:13: wrapcheck: error returned from external package is unwrapped: sig: func example.com/dep.Slice() error",
		"a.go:15: wrapcheck: error returned from external package is unwrapped: sig: func example.com/dep.Literal(seq func(func(int) bool)) error",
		"a.go:17: wrapcheck: error returned from external package is unwrapped: sig: func (example.com/dep.T).Find(seq func(func(int) bool)) (#rv1 int, #rv2 error)",
		"a.go:19: wrapcheck: error returned from external package is unwrapped: sig: func net/http.ParseCookie(line string) (#rv1 []*net/http.Cookie, #rv2 error)",
	}
	got := lint(t, dir, nil, nil, "v1", "wrapcheck").findings
	if !slices.Equal(got, want) {
		t.Fatalf("findings:\n%q\nwant golangci-lint 2.15.0's, which reads another module and the standard library from compiler export data:\n%q", got, want)
	}
}

func TestWrapcheckResultNamesOfGenericLinedAndCgoCallees(t *testing.T) {
	needCCompiler(t)
	t.Setenv("CGO_ENABLED", "1")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n\nrequire (\n\texample.com/cdep v0.0.0\n\texample.com/dep v0.0.0\n)\n\nreplace example.com/dep => ./dep\n\nreplace example.com/cdep => ./cdep\n")
	writeFile(t, filepath.Join(dir, "dep", "go.mod"), "module example.com/dep\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "cdep", "go.mod"), "module example.com/cdep\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "dep", "dep.go"), `package dep

import "errors"

var errBad = errors.New("bad")

func values(yield func(int) bool) {}

func NewErr[A any](arg A) error {
	for range values {
		return nil
	}
	return nil
}

func Pair[A any, B comparable](a A, b B) error {
	for range values {
		return errBad
	}
	return nil
}

func Multi[S ~[]E, E any](s S) (int, error) {
	for range values {
		return 0, errBad
	}
	return 0, nil
}

type Box[T any] struct{}

func (Box[T]) Gen(v T) error {
	for range values {
		return errBad
	}
	return nil
}

func Seq[S ~func(func(int) bool)](s S) error {
	for range s {
		return errBad
	}
	return nil
}

func Plain() error {
	for range values {
		return errBad
	}
	return nil
}

func Slice() error {
	for range []int{1} {
		return errBad
	}
	return nil
}
`)
	writeFile(t, filepath.Join(dir, "dep", "line.go"), "package dep\n\n//line nonexistent-generated.go:200:1\nfunc Lined() error {\n\tfor range values {\n\t\treturn errBad\n\t}\n\treturn nil\n}\n")
	writeFile(t, filepath.Join(dir, "cdep", "c.go"), "package cdep\n\n// int one(void) { return 1; }\nimport \"C\"\n\nimport \"errors\"\n\nvar errBad = errors.New(\"bad\")\n\nfunc values(yield func(int) bool) {}\n\nfunc Find() error {\n\tfor range values {\n\t\tif C.one() > 0 {\n\t\t\treturn errBad\n\t\t}\n\t}\n\treturn nil\n}\n")
	writeFile(t, filepath.Join(dir, "a.go"), `package m

import (
	"example.com/cdep"
	"example.com/dep"
)

func A() error { return dep.NewErr(3) }

func B() error { return dep.Pair(1, "x") }

func C() (int, error) { return dep.Multi([]int{1}) }

func D() error { return dep.Box[string]{}.Gen("x") }

func E(s func(func(int) bool)) error { return dep.Seq(s) }

func F() error { return dep.Lined() }

func G() error { return cdep.Find() }

func H() error { return dep.Plain() }

func I() error { return dep.Slice() }
`)
	const msg = "wrapcheck: error returned from external package is unwrapped: sig: "
	want := []string{
		"a.go:8: " + msg + "func example.com/dep.NewErr[A any](arg A) (#rv1 error)",
		"a.go:10: " + msg + "func example.com/dep.Pair[A any, B comparable](a A, b B) (#rv1 error)",
		"a.go:12: " + msg + "func example.com/dep.Multi[S ~[]E, E any](s S) (#rv1 int, #rv2 error)",
		"a.go:14: " + msg + "func (example.com/dep.Box[string]).Gen(v string) (#rv1 error)",
		"a.go:16: " + msg + "func example.com/dep.Seq[S ~func(func(int) bool)](s S) (#rv1 error)",
		"a.go:18: " + msg + "func example.com/dep.Lined() (#rv1 error)",
		"a.go:20: " + msg + "func example.com/cdep.Find() (#rv1 error)",
		"a.go:22: " + msg + "func example.com/dep.Plain() (#rv1 error)",
		"a.go:24: " + msg + "func example.com/dep.Slice() error",
	}
	got := lint(t, dir, nil, nil, "v1", "wrapcheck").findings
	if !slices.Equal(got, want) {
		t.Fatalf("findings:\n%q\nwant golangci-lint 2.15.0's:\n%q", got, want)
	}
}
