package host

import (
	"fmt"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// ConfigureGovet sets the flags settings names on the govet pass a, as golangci-lint does, and returns it.
func ConfigureGovet(a *analysis.Analyzer, settings map[string]any) (*analysis.Analyzer, error) {
	flags, err := typedapi.GovetFlags(a.Name, settings)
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
