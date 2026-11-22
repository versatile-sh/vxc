package typed

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/copylock"
	"golang.org/x/tools/go/analysis/passes/errorsas"
	"golang.org/x/tools/go/analysis/passes/lostcancel"
	"golang.org/x/tools/go/analysis/passes/nilness"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/analysis/passes/unusedresult"

	"github.com/versatile-sh/vxc/lint/typed/errstring"
	"github.com/versatile-sh/vxc/lint/typed/noskipenv"
)

// Analyzer is a go/analysis analyzer the engine can run, with the imports it needs to report anything: a package that
// imports none of Imports cannot get a finding from it. A nil Imports means it may report in any package.
type Analyzer struct {
	*analysis.Analyzer
	Imports []string
	Linter  string
}

// Registry lists every analyzer vxlint can run, by name.
var Registry = map[string]Analyzer{
	copylock.Analyzer.Name:     {Analyzer: copylock.Analyzer, Linter: "govet"},
	errorsas.Analyzer.Name:     {Analyzer: errorsas.Analyzer, Imports: []string{"errors"}, Linter: "govet"},
	errstring.Analyzer.Name:    {Analyzer: errstring.Analyzer},
	noskipenv.Analyzer.Name:    {Analyzer: noskipenv.Analyzer, Imports: []string{"testing"}},
	lostcancel.Analyzer.Name:   {Analyzer: lostcancel.Analyzer, Imports: []string{"context"}, Linter: "govet"},
	nilness.Analyzer.Name:      {Analyzer: nilness.Analyzer, Linter: "govet"},
	printf.Analyzer.Name:       {Analyzer: printf.Analyzer, Linter: "govet"},
	unusedresult.Analyzer.Name: {Analyzer: unusedresult.Analyzer, Linter: "govet"},
}

// Names returns the registered analyzer names in order.
func Names() []string {
	out := make([]string, 0, len(Registry))
	for n := range Registry {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Select returns the analyzers named, all of them for "all", or an error naming an unknown one.
func Select(names []string) ([]Analyzer, error) {
	if slices.Contains(names, "all") {
		names = Names()
	}
	var out []Analyzer
	for _, n := range names {
		a, ok := Registry[n]
		if !ok {
			return nil, fmt.Errorf("unknown typed analyzer %q; known: %s", n, strings.Join(Names(), ", "))
		}
		if !slices.ContainsFunc(out, func(b Analyzer) bool { return b.Name == n }) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b Analyzer) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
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
