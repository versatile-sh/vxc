package host_test

import (
	"slices"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestIfaceSettingsAreRaceFreeAcrossConcurrentRuns(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "iface" })
	plain, err := host.Linters[i].Configure(map[string]any{"enable": []any{"unused"}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for n := range 8 {
		if n%2 == 0 {
			wg.Go(func() { analysistest.Run(t, analysistest.TestData(), plain, "ifacea") })
			continue
		}
		skip, err := host.Linters[i].Configure(map[string]any{
			"enable":   []any{"unused"},
			"settings": map[string]any{"unused": map[string]any{"exclude": []any{"ifacea", "ifaceb"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		wg.Go(func() { analysistest.Run(t, analysistest.TestData(), skip, "ifaceb") })
	}
	wg.Wait()
}
