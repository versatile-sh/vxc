package host

import (
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/govetflag"
)

// ConfigureGovet sets the flags settings names on the govet pass a, as golangci-lint does, and returns it.
func ConfigureGovet(a *analysis.Analyzer, settings map[string]any) (*analysis.Analyzer, error) {
	if c, ok := govetConfigure()[a]; ok {
		return c(settings)
	}
	return govetflag.For(a)(settings)
}

var govetConfigure = sync.OnceValue(func() map[*analysis.Analyzer]func(map[string]any) (*analysis.Analyzer, error) {
	out := make(map[*analysis.Analyzer]func(map[string]any) (*analysis.Analyzer, error), len(GovetPasses))
	for _, a := range GovetPasses {
		out[a] = govetflag.For(a)
	}
	return out
})
