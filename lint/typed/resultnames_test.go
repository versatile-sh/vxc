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
