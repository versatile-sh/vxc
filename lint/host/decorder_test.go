package host_test

import (
	"slices"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestDecorderSettingsAreRaceFreeAndDoNotLeakAcrossConcurrentRuns(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "decorder" })
	on, err := host.Linters[i].Configure(map[string]any{"disable-dec-order-check": false})
	if err != nil {
		t.Fatal(err)
	}
	off, err := host.Linters[i].Configure(nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for n := range 16 {
		wg.Go(func() {
			if n%2 == 0 {
				analysistest.Run(t, analysistest.TestData(), on, "decorderorder")
				return
			}
			analysistest.Run(t, analysistest.TestData(), off, "decorderoff")
		})
	}
	wg.Wait()
}
