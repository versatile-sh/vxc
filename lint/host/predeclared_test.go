package host_test

import (
	"bytes"
	"slices"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/host/internal/shared"
)

func TestPredeclared(t *testing.T) {
	runHosted(t, "predeclared", "predeclared", map[string]any{})
	runHosted(t, "predeclared", "predeclaredset", map[string]any{"ignore": []any{"new"}, "qualified-name": true})
	runHosted(t, "predeclared", "predeclareddeclare", map[string]any{"mode": []any{"declare"}})
}

func TestPredeclaredReconfiguration(t *testing.T) {
	runHosted(t, "predeclared", "predeclareddeclare", map[string]any{"mode": []any{"declare", "shadow"}})
	runHosted(t, "predeclared", "predeclared", map[string]any{"mode": []any{"shadow"}})
	runHosted(t, "predeclared", "predeclareddeclare", map[string]any{"mode": []any{"declare"}})
	runHosted(t, "predeclared", "predeclared", map[string]any{})
}

func TestPredeclaredSettingsAreRaceFreeAcrossConcurrentRuns(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "predeclared" })
	var wg sync.WaitGroup
	for n := range 8 {
		pkg, settings := "predeclared", map[string]any{}
		if n%2 == 0 {
			pkg, settings = "predeclaredset", map[string]any{"ignore": []any{"new"}, "qualified-name": true}
		}
		a, err := host.Linters[i].Configure(settings)
		if err != nil {
			t.Fatal(err)
		}
		wg.Go(func() { analysistest.Run(t, analysistest.TestData(), a, pkg) })
	}
	wg.Wait()
}

func TestPredeclaredUnknownModeWarnsAndFallsBackToShadow(t *testing.T) {
	var buf bytes.Buffer
	prev := shared.Warnings
	shared.Warnings = &buf
	t.Cleanup(func() { shared.Warnings = prev })
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "predeclared" })
	a, err := host.Linters[i].Configure(map[string]any{"mode": []any{"bogus"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "predeclared: unsupported mode \"bogus\"\n"; buf.String() != want {
		t.Fatalf("warnings = %q, want %q", buf.String(), want)
	}
	analysistest.Run(t, analysistest.TestData(), a, "predeclared")
}
