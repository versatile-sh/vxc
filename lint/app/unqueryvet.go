package app

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/coverage"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type linterLoads struct {
	load map[string]string
	rule map[string]string
}

var inventoryLoads = sync.OnceValue(func() linterLoads {
	l := linterLoads{load: map[string]string{}, rule: map[string]string{}}
	inv, err := coverage.Load()
	if err != nil {
		return l
	}
	for _, x := range inv.Linters {
		l.load[x.Name] = x.Load
		if x.Status == coverage.Native && x.Vxlint != "" && !strings.ContainsAny(x.Vxlint, ", ") {
			l.rule[x.Vxlint] = x.Name
		}
	}
	return l
})

func runLinters(as []typedapi.Entry, chosen []port.SyntaxRule, delegated []string) []string {
	loads := inventoryLoads()
	var out []string
	for _, a := range as {
		if a.Linter != "" {
			out = append(out, a.Linter)
		}
	}
	for _, r := range chosen {
		if l, ok := loads.rule[r.Name()]; ok {
			out = append(out, l)
		}
	}
	return append(out, delegated...)
}

func othersLoadTypes(self string, linters []string) bool {
	loads := inventoryLoads()
	for _, n := range linters {
		if n == self {
			continue
		}
		if l, ok := loads.load[n]; !ok || l != "Syntax" {
			return true
		}
	}
	return false
}

func typedSettings(opts map[string]map[string]any, as []typedapi.Entry, chosen []port.SyntaxRule, delegated []string) map[string]map[string]any {
	if !slices.ContainsFunc(as, func(e typedapi.Entry) bool { return e.Name == "unqueryvet" }) {
		return opts
	}
	out := maps.Clone(opts)
	if out == nil {
		out = map[string]map[string]any{}
	}
	u := maps.Clone(out["unqueryvet"])
	if u == nil {
		u = map[string]any{}
	}
	u[typedapi.UnqueryvetTypesInfo] = othersLoadTypes("unqueryvet", runLinters(as, chosen, delegated))
	out["unqueryvet"] = u
	return out
}

func typedOptions(cfg *rules.Config) map[string]map[string]any {
	if cfg == nil {
		return nil
	}
	return cfg.TypedOpts
}
