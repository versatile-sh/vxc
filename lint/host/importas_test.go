package host_test

import "testing"

func TestImportas(t *testing.T) {
	runHosted(t, "importas", "importas", map[string]any{})
	set := map[string]any{
		"no-unaliased": true, "no-extra-aliases": true,
		"alias": []any{
			map[string]any{"pkg": "errors", "alias": ""},
			map[string]any{"pkg": "fmt", "alias": "format"},
			map[string]any{"pkg": `net/(\w+)`, "alias": "net$1"},
		},
	}
	runHosted(t, "importas", "importasset", set)
	runHosted(t, "importas", "importas", map[string]any{})
	if err := configureHosted("importas", map[string]any{"alias": []any{map[string]any{"pkg": "(", "alias": "x"}}}); err == nil {
		t.Fatal("an invalid pkg pattern was accepted")
	}
}
