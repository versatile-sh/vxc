package doccomment

import (
	"regexp"
	"testing"
)

func TestIsDirectiveMatchesItsExpression(t *testing.T) {
	re := regexp.MustCompile(`^(//(go:|line |export |extern |[a-z0-9]+:\S)|// ?\+build )`)
	for _, s := range []string{
		"", "//", "// ", "//go:build x", "//go:", "//line a.go:1", "//line", "//export F", "//extern f", "// +build linux", "//+build linux",
		"//  +build x", "//+build", "//nolint:gosec", "//nolint: gosec", "//a:", "//a:b", "//a:\t", "//a:\n", "//:x", "// a:b", "//A:b", "//a1:é", "//a1:\xff",
		"//a-b:c", "// TODO", "//lint:ignore X y", "//sys:x", "///go:build", "/*go:x*/",
	} {
		if got, want := isDirective([]byte(s)), re.MatchString(s); got != want {
			t.Errorf("%q: got %v, want %v", s, got, want)
		}
	}
}
