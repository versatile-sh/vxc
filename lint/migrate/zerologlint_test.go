package migrate

import (
	"slices"
	"testing"
)

func TestZerologlintIsNotDelegated(t *testing.T) {
	for _, cfg := range []string{
		"version: \"2\"\nlinters:\n  default: none\n  enable: [zerologlint]\n",
		"linters:\n  disable-all: true\n  enable: [zerologlint]\n",
	} {
		res, rc := migrated(t, cfg)
		if slices.Contains(res.Delegate, "zerologlint") {
			t.Errorf("%q: zerologlint is delegated to golangci-lint, want the native port", cfg)
		}
		if it, ok := item(res, "zerologlint"); !ok || it.Status != Migrated {
			t.Errorf("%q: item %+v, want zerologlint migrated", cfg, it)
		}
		if rc == nil || !slices.Contains(rc.Typed, "zerologlint") {
			t.Errorf("%q: the written config does not run typed zerologlint", cfg)
		}
	}
}
