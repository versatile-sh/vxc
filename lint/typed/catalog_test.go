package typed_test

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/tools/staticcheck/quickfix"
	"github.com/versatile-sh/vxc/tools/staticcheck/simple"
	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck"
	"github.com/versatile-sh/vxc/tools/staticcheck/stylecheck"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/typed/full"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestCatalogListsTheRegistry(t *testing.T) {
	if got, want := typedapi.Names(), full.Names(); !slices.Equal(got, want) {
		t.Fatalf("typedapi.Names() = %v, full.Names() = %v", got, want)
	}
	entries, err := typedapi.Select([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if a := full.Registry[e.Name]; a.Linter != e.Linter {
			t.Errorf("%s: catalog linter %q, registry linter %q", e.Name, e.Linter, a.Linter)
		}
	}
	for g, names := range full.Members {
		if !slices.Equal(typedapi.Members()[g], names) {
			t.Errorf("linter %s: catalog %v, registry %v", g, typedapi.Members()[g], names)
		}
	}
	for g, names := range typedapi.Groups() {
		for _, n := range names {
			if _, ok := full.Registry[n]; !ok {
				t.Errorf("group %s names %s, which the registry lacks", g, n)
			}
		}
	}
}

func TestCatalogKnowsWhichHostedLintersTakeSettings(t *testing.T) {
	for _, l := range host.Linters {
		if got := typedapi.TakesSettings(l.Name); got != (l.Configure != nil) {
			t.Errorf("%s: typedapi.TakesSettings = %v, host Configure set = %v", l.Name, got, l.Configure != nil)
		}
	}
}

func TestStaticcheckDocsAreTheCompiledDocs(t *testing.T) {
	for _, a := range slices.Concat(staticcheck.Analyzers, simple.Analyzers, stylecheck.Analyzers, quickfix.Analyzers) {
		if want := a.Doc.Compile().String(); a.Analyzer.Doc != want {
			t.Errorf("%s: Doc differs from its compiled documentation:\n%q\nwant\n%q", a.Analyzer.Name, a.Analyzer.Doc, want)
		}
	}
}
