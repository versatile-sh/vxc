package typed

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func TestEveryAnalyzerOfASyntaxModeLinterRunsOnAPackageThatDoesNotCompile(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	syntax := map[string]bool{}
	for _, l := range inv.Linters {
		syntax[l.Name] = l.Load == "Syntax"
	}
	for name, a := range full.Registry {
		if !syntax[name] && !syntax[a.Linter] {
			continue
		}
		for _, an := range []string{a.Name, nativeName(a)} {
			if an != "" && !syntaxOnly()[an] {
				t.Errorf("%s (linter %q) is syntax-mode in golangci-lint, but analyzer %s is skipped on an ill-typed package", name, a.Linter, an)
			}
		}
	}
}

func nativeName(a Analyzer) string {
	if a.Native == nil {
		return ""
	}
	return a.Native.Name
}
