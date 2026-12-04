package migrate

import (
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
)

func TestDefaultAllDelegatesEnabledGapsFromTheV2Inventory(t *testing.T) {
	previous := loadInventory
	loadInventory = func() (coverage.Inventory, error) {
		return coverage.Inventory{Linters: []coverage.Linter{
			{Name: "gochecknoinits", Kind: "linter"},
			{Name: "enabled-gap", Kind: "linter"},
			{Name: "disabled-gap", Kind: "linter"},
			{Name: "gofmt", Kind: "formatter"},
		}}, nil
	}
	t.Cleanup(func() { loadInventory = previous })

	res, err := golangciIn(t, `version: "2"
linters:
  default: all
  disable: [disabled-gap]
`)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Delegate, []string{"enabled-gap"}) {
		t.Fatalf("delegate %v, want only enabled-gap", res.Delegate)
	}
	if !slices.Equal(res.Lost(), []string{"enabled-gap"}) {
		t.Fatalf("lost %v, want only enabled-gap", res.Lost())
	}
	if !strings.Contains(res.Config, "no-init") || strings.Contains(res.Config, "typed:") {
		t.Fatalf("only native rules in the reference inventory should run:\n%s", res.Config)
	}
}
