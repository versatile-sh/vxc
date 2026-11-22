package coverage_test

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typed"
)

var update = flag.Bool("update", false, "rewrite docs/linters-coverage.md")

func TestDocIsCurrent(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("..", "..", "docs", "linters-coverage.md")
	want := coverage.Render(inv)
	if *update {
		if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatal("docs/linters-coverage.md is stale: go test ./lint/coverage -update")
	}
}

func TestStatusMatchesCode(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	native := append(rules.Names(), "nolint-unused")
	for _, l := range inv.Linters {
		if !slices.Contains([]coverage.Status{coverage.Native, coverage.Hosted, coverage.Partial, coverage.Vxfmt, coverage.Missing}, l.Status) {
			t.Errorf("%s: unknown status %q", l.Name, l.Status)
		}
		if (l.Status == coverage.Missing) != (l.Vxlint == "") {
			t.Errorf("%s: status %s with vxlint %q", l.Name, l.Status, l.Vxlint)
		}
		for _, id := range strings.Split(l.Vxlint, ", ") {
			switch {
			case id == "" || l.Status == coverage.Vxfmt:
			case strings.HasPrefix(id, "typed "):
				n := strings.TrimPrefix(id, "typed ")
				if _, ok := typed.Registry[n]; !ok && typed.Groups[n] == nil {
					t.Errorf("%s: typed analyzer or group %q is not registered", l.Name, n)
				}
			case !slices.Contains(native, id):
				t.Errorf("%s: rule %q is not a vxlint rule", l.Name, id)
			}
		}
		if l.Status == coverage.Hosted && !strings.HasPrefix(l.Vxlint, "typed ") {
			t.Errorf("%s: hosted but runs no typed analyzer", l.Name)
		}
	}
}
