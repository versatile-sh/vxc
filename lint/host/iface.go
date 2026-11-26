package host

import (
	"fmt"
	"sync"

	"github.com/uudashr/iface/identical"
	"github.com/uudashr/iface/opaque"
	"github.com/uudashr/iface/unexported"
	"github.com/uudashr/iface/unused"
	"github.com/uudashr/iface/unusedmethod"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var (
	ifaceMu  sync.RWMutex
	ifaceKey string
)

func ifaceAll() map[string]*analysis.Analyzer {
	return map[string]*analysis.Analyzer{
		"identical":    identical.Analyzer,
		"opaque":       opaque.Analyzer,
		"unexported":   unexported.Analyzer,
		"unused":       unused.Analyzer,
		"unusedmethod": unusedmethod.Analyzer,
	}
}

func ifaceLinter() Linter {
	def := typedapi.IfaceSettings{Enable: []string{"identical"}}
	return Linter{Name: "iface", Analyzer: ifaceAnalyzer(def), Configure: func(m map[string]any) (*analysis.Analyzer, error) {
		s, err := typedapi.DecodeIface(m)
		if err != nil {
			return nil, err
		}
		return ifaceAnalyzer(s), nil
	}}
}

func ifaceAnalyzer(s typedapi.IfaceSettings) *analysis.Analyzer {
	all := ifaceAll()
	subs := make([]*analysis.Analyzer, 0, len(s.Enable))
	for _, n := range s.Enable {
		subs = append(subs, all[n])
	}
	key := fmt.Sprint(s.Flags)
	return &analysis.Analyzer{
		Name:     "iface",
		Doc:      "reports interface pollution, with golangci-lint's iface analyzers, settings and wording",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			for {
				ifaceMu.RLock()
				if ifaceKey == key {
					defer ifaceMu.RUnlock()
					return nil, runSubs(pass, subs)
				}
				ifaceMu.RUnlock()
				ifaceMu.Lock()
				ifaceApply(all, s.Flags)
				ifaceKey = key
				ifaceMu.Unlock()
			}
		},
	}
}

func ifaceApply(all map[string]*analysis.Analyzer, flags map[string]map[string]string) {
	for name, a := range all {
		if a.Flags.Lookup("exclude") != nil {
			_ = a.Flags.Set("exclude", "")
		}
		_ = a.Flags.Set("nerd", "false")
		for k, v := range flags[name] {
			if err := a.Flags.Set(k, v); err != nil {
				panic(err)
			}
		}
	}
}
