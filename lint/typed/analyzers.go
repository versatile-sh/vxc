package typed

import (
	"slices"

	"golang.org/x/tools/go/analysis"
)

func ported(opts Options) ([]Analyzer, string) {
	out, salt := slices.Clone(opts.Analyzers), opts.Settings
	awaiting := extensionOf(opts.Analyzers).AwaitingFlip
	for i, a := range out {
		if a.Native != nil && opts.Levers.Native && !slices.Contains(opts.Hosted, a.Name) && (opts.Levers.NativeIR || awaiting == nil || !awaiting(a.Name)) {
			out[i].Analyzer = a.Native
			salt += ";native:" + a.Name
		}
	}
	return out, salt
}

func closure(as []*analysis.Analyzer) []*analysis.Analyzer {
	var out []*analysis.Analyzer
	seen := map[*analysis.Analyzer]bool{}
	var add func(*analysis.Analyzer)
	add = func(a *analysis.Analyzer) {
		if seen[a] {
			return
		}
		seen[a] = true
		for _, r := range a.Requires {
			add(r)
		}
		out = append(out, a)
	}
	for _, a := range as {
		add(a)
	}
	return out
}

func factAnalyzers(as []*analysis.Analyzer) []*analysis.Analyzer {
	var with []*analysis.Analyzer
	for _, a := range closure(as) {
		if len(a.FactTypes) > 0 {
			with = append(with, a)
		}
	}
	return closure(with)
}
