package host_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func runHosted(t *testing.T, linter, pkg string, settings map[string]any) {
	t.Helper()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == linter })
	if i < 0 {
		t.Fatalf("%s is not hosted", linter)
	}
	a, err := host.Linters[i].Configure(settings)
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, pkg)
}

func configureHosted(linter string, settings map[string]any) error {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == linter })
	_, err := host.Linters[i].Configure(settings)
	return err
}

func TestModernize(t *testing.T) {
	runHosted(t, "modernize", "modernize", map[string]any{})
	runHosted(t, "modernize", "modernizedisable", map[string]any{"disable": []any{"any", "slicescontains"}})
	if err := configureHosted("modernize", map[string]any{"disable": []any{"nosuch"}}); err == nil {
		t.Fatal("an unknown modernize analyzer was accepted")
	}
}
