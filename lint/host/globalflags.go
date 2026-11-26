package host

import (
	"maps"
	"sync"

	"golang.org/x/tools/go/analysis"
)

type globalFlags struct {
	upstream *analysis.Analyzer
	mu       sync.RWMutex
	applied  map[string]string
}

func (g *globalFlags) with(values map[string]string) *analysis.Analyzer {
	a := *g.upstream
	a.Run = func(pass *analysis.Pass) (any, error) {
		for {
			g.mu.RLock()
			if g.applied != nil && maps.Equal(g.applied, values) {
				defer g.mu.RUnlock()
				return g.upstream.Run(pass)
			}
			g.mu.RUnlock()
			g.mu.Lock()
			for k, v := range values {
				if err := g.upstream.Flags.Set(k, v); err != nil {
					g.applied = nil
					g.mu.Unlock()
					return nil, err
				}
			}
			g.applied = values
			g.mu.Unlock()
		}
	}
	return &a
}
