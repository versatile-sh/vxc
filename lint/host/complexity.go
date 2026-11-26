package host

import (
	"strconv"
	"sync"

	"golang.org/x/tools/go/analysis"
)

func limitOr(v *int, def int) int {
	if v == nil {
		return def
	}
	return *v
}

type flagGate struct {
	mu      sync.RWMutex
	applied *string
}

func (g *flagGate) run(key string, apply func() error, run func() (any, error)) (any, error) {
	for {
		g.mu.RLock()
		if g.applied != nil && *g.applied == key {
			defer g.mu.RUnlock()
			return run()
		}
		g.mu.RUnlock()
		g.mu.Lock()
		if g.applied == nil || *g.applied != key {
			if err := apply(); err != nil {
				g.mu.Unlock()
				return nil, err
			}
			g.applied = &key
		}
		g.mu.Unlock()
	}
}

func setFlags(a *analysis.Analyzer, kv ...string) func() error {
	return func() error {
		for i := 0; i < len(kv); i += 2 {
			if err := a.Flags.Set(kv[i], kv[i+1]); err != nil {
				return err
			}
		}
		return nil
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
