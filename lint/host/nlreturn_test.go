package host_test

import (
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestNlreturn(t *testing.T) {
	runHosted(t, "nlreturn", "nlreturn", map[string]any{})
	runHosted(t, "nlreturn", "nlreturnset", map[string]any{"block-size": 3})
}

func TestNlreturnConfiguredTwice(t *testing.T) {
	two, err := nlreturnHosted().Configure(map[string]any{"block-size": 2})
	if err != nil {
		t.Fatal(err)
	}
	one, err := nlreturnHosted().Configure(map[string]any{"block-size": 1})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), two, "nlreturntwo")
	analysistest.Run(t, analysistest.TestData(), one, "nlreturnone")
}

func nlreturnHosted() host.Linter {
	for _, l := range host.Linters {
		if l.Name == "nlreturn" {
			return l
		}
	}
	panic("nlreturn is not hosted")
}

func TestNlreturnConcurrentRuns(t *testing.T) {
	two := configureNlreturn(t, 2)
	one := configureNlreturn(t, 1)
	var wg sync.WaitGroup
	for range 25 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			analysistest.Run(t, analysistest.TestData(), two, "nlreturntwo")
		}()
		go func() {
			defer wg.Done()
			analysistest.Run(t, analysistest.TestData(), one, "nlreturnone")
		}()
	}
	wg.Wait()
}

func configureNlreturn(t *testing.T, size int) *analysis.Analyzer {
	t.Helper()
	a, err := nlreturnHosted().Configure(map[string]any{"block-size": size})
	if err != nil {
		t.Fatal(err)
	}
	return a
}
