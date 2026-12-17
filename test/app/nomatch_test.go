package app_test

import (
	"slices"
	"testing"
)

func TestPatternsThatMatchNoPackageEndAsGoTestDoes(t *testing.T) {
	files := map[string]string{"go.mod": modOf, "a/a_test.go": "package a\n\n" + passing, "bare/b.go": "package bare\n", "empty/readme": "", "off/o.go": "//go:build never\n\npackage off\n"}
	cases := []struct {
		name     string
		patterns []string
		fails    bool
	}{
		{"nothing matches", []string{"./empty/..."}, true},
		{"two patterns, nothing matches", []string{"./empty/...", "./empty/..."}, true},
		{"one of two matches nothing", []string{"./empty/...", "./a/..."}, false},
		{"only a package without tests", []string{"./bare/..."}, false},
		{"only a package whose build lines are off", []string{"./off/..."}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := coverRepo(t, files)
			if code, out := goTest(t, dir, c.patterns...); (code != 0) != c.fails {
				t.Fatalf("go test: code %d\n%s", code, out)
			}
			for _, flags := range [][]string{{"-all", "-build", "go"}, {"-all", "-build", "scheduled"}, {"-since", "HEAD"}} {
				for _, test := range [][]string{nil, {"--", "-json"}} {
					for range 2 {
						if code, out, errOut := run(t, dir, slices.Concat(flags, c.patterns, test)...); (code != 0) != c.fails {
							t.Errorf("%v %v: code %d, go test fails: %t\n%s%s", flags, test, code, c.fails, out, errOut)
						}
					}
				}
			}
		})
	}
}
