package slogstyle_test

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/rules/slogstyle"
)

func TestImportsNameTheCustomFunctionPackages(t *testing.T) {
	got := slogstyle.Imports(map[string]any{"custom-funcs": []any{
		map[string]any{"name": "example.com/p.Plain"},
		map[string]any{"name": "(*example.com/q.T).Warn"},
		map[string]any{"name": "(gopkg.in/r.v1.T).Info"},
		map[string]any{"name": "Bare"},
	}})
	if want := []string{"log/slog", "example.com/p", "example.com/q", "gopkg.in/r.v1"}; !slices.Equal(got, want) {
		t.Fatalf("Imports = %q, want %q", got, want)
	}
	if got := slogstyle.Imports(map[string]any{"kv-only": "yes"}); got != nil {
		t.Fatalf("Imports of undecodable settings = %q, want nil", got)
	}
}
