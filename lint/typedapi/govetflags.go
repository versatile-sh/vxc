package typedapi

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

// GovetSettings names the flags each go vet pass takes, by pass name; a pass without flags has no entry.
var GovetSettings = sync.OnceValue(func() map[string][]string {
	return map[string][]string{
		"composites":       {"whitelist"},
		"findcall":         {"name"},
		"inline":           {"allow_binding_decl", "lazy_edits"},
		"printf":           {"funcs"},
		"shadow":           {"strict"},
		"testinggoroutine": {"subtest"},
		"unusedresult":     {"funcs", "stringmethods"},
	}
})

// GovetFlags validates a golangci-lint govet.settings entry for the pass named name and returns the flag values it sets.
func GovetFlags(name string, settings map[string]any) (map[string]string, error) {
	if !slices.Contains(govet, name) {
		return nil, fmt.Errorf("govet has no analyzer %s", name)
	}
	out := make(map[string]string, len(settings))
	for k, v := range settings {
		if !slices.Contains(GovetSettings()[name], k) {
			return nil, fmt.Errorf("govet analyzer %s has no setting %s", name, k)
		}
		out[k] = flagValue(v)
	}
	return out, nil
}

func flagValue(v any) string {
	list, ok := v.([]any)
	if !ok {
		return fmt.Sprint(v)
	}
	parts := make([]string, len(list))
	for i, e := range list {
		parts[i] = fmt.Sprint(e)
	}
	return strings.Join(parts, ",")
}
