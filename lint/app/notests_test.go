package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

const rangeIndexSource = `package m

type P struct{ xs []int }

type PS []*P

func load() (map[string]int, error) { return nil, nil }

func (cp PS) Provision() error {
	for i := range cp {
		mods, err := load()
		if err != nil {
			return err
		}
		for _, v := range mods {
			cp[i].xs = append(cp[i].xs, v)
		}
	}
	return nil
}
`

const rangeIndexTest = `package m

import "testing"

func TestProvision(t *testing.T) {
	if err := (PS{&P{}}).Provision(); err != nil {
		t.Fatal(err)
	}
}
`

const g602Config = "version: \"2\"\nlinters:\n  default: none\n  enable: [gosec]\n  settings:\n    gosec:\n      includes: [G602]\n"

func reportsG602(t *testing.T, args ...string) bool {
	t.Helper()
	out, errOut, err := lint(append([]string{"-delegate=false"}, args...)...)
	if err != nil && !errors.Is(err, app.ErrFindings) {
		t.Fatalf("%v: %s", err, errOut)
	}
	return strings.Contains(out, "a.go:16:6: G602")
}

func TestRunTestsFalseChecksThePackageWithoutTests(t *testing.T) {
	for _, c := range []struct {
		name, run string
		want      bool
	}{
		{"tests true checks the test variant", "", true},
		{"tests false checks the package alone", "run:\n  tests: false\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"a.go": rangeIndexSource, "a_test.go": rangeIndexTest, ".golangci.yml": c.run + g602Config})
			if got := reportsG602(t, "-no-cache", dir); got != c.want {
				t.Errorf("G602 at a.go:16:6 reported = %v, want %v (golangci-lint 2.15.0)", got, c.want)
			}
		})
	}
}

func TestRunTestsToggleOnOneCacheKeepsEachAnswer(t *testing.T) {
	dir := fixture(t, map[string]string{"a.go": rangeIndexSource, "a_test.go": rangeIndexTest, ".golangci.yml": g602Config})
	cache := t.TempDir()
	for i, run := range []string{"", "run:\n  tests: false\n", "", "run:\n  tests: false\n"} {
		vxlinttest.Write(t, dir, map[string]string{".golangci.yml": run + g602Config})
		if got, want := reportsG602(t, "-cache-dir", cache, dir), run == ""; got != want {
			t.Errorf("run %d (%q): G602 reported = %v, want %v", i, run, got, want)
		}
	}
}

func TestNarrowTestExcludeKeepsTheTestVariant(t *testing.T) {
	dir := fixture(t, map[string]string{"a.go": rangeIndexSource, "a_test.go": rangeIndexTest, "x_test.go": "package m\n",
		"vxc.yml": "lint:\n  typed: [gosec]\n  typed-options:\n    gosec:\n      includes: [G602]\n  exclude: ['**/x_test.go']\n"})
	if !reportsG602(t, "-no-cache", dir) {
		t.Error("G602 at a.go:16:6 not reported: an exclude of x_test.go dropped every test")
	}
}
