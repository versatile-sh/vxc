package host

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// GovetFlags validates a golangci-lint govet.settings entry for the pass named name and returns the flag values it sets.
func GovetFlags(name string, settings map[string]any) (map[string]string, error) {
	var pass *analysis.Analyzer
	for _, a := range GovetPasses {
		if a.Name == name {
			pass = a
		}
	}
	if pass == nil {
		return nil, fmt.Errorf("govet has no analyzer %s", name)
	}
	out := make(map[string]string, len(settings))
	for k, v := range settings {
		if pass.Flags.Lookup(k) == nil {
			return nil, fmt.Errorf("govet analyzer %s has no setting %s", name, k)
		}
		out[k] = flagValue(v)
	}
	return out, nil
}

// ConfigureGovet sets the flags settings names on the govet pass a, as golangci-lint does, and returns it.
func ConfigureGovet(a *analysis.Analyzer, settings map[string]any) (*analysis.Analyzer, error) {
	flags, err := GovetFlags(a.Name, settings)
	if err != nil {
		return nil, err
	}
	for k, v := range flags {
		if err := a.Flags.Set(k, v); err != nil {
			return nil, fmt.Errorf("govet analyzer %s setting %s: %w", a.Name, k, err)
		}
	}
	return a, nil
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
