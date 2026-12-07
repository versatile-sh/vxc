package golangcisettings_test

import (
	"errors"
	"runtime"
	"testing"

	"github.com/versatile-sh/vxc/kit/golangcisettings"
)

func TestGosecConcurrencyDefaultsToGOMAXPROCS(t *testing.T) {
	s, err := golangcisettings.Load()
	if err != nil {
		t.Fatal(err)
	}
	gosec, _ := s.Defaults.Linters["gosec"].(map[string]any)
	if gosec["concurrency"] != runtime.GOMAXPROCS(0) {
		t.Errorf("the default of gosec.concurrency is %v, golangci-lint 2.15.0 sets runtime.GOMAXPROCS(0), %d", gosec["concurrency"], runtime.GOMAXPROCS(0))
	}
	doc, err := golangcisettings.DecodeConfig(map[string]any{"version": "2", "linters": map[string]any{"settings": map[string]any{"gosec": map[string]any{"concurrency": []any{1}}}}}, golangcisettings.Run)
	if de := (*golangcisettings.Error)(nil); !errors.As(err, &de) {
		t.Fatalf("a list for gosec.concurrency decodes: %v", err)
	}
	got := doc["linters"].(map[string]any)["settings"].(map[string]any)["gosec"].(map[string]any)["concurrency"]
	if got != runtime.GOMAXPROCS(0) {
		t.Errorf("gosec.concurrency keeps %v when its value does not decode, golangci-lint 2.15.0 keeps its default, %d", got, runtime.GOMAXPROCS(0))
	}
}
