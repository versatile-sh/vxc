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
	"honnef.co/go/tools/staticcheck"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/typed/errstring"
	"github.com/versatile-sh/vxc/lint/typed/noskipenv"
)

// Analyzer is a go/analysis analyzer the engine can run, with the imports it needs to report anything: a package that
// imports none of Imports cannot get a finding from it. A nil Imports means it may report in any package.
type Analyzer struct {
	*analysis.Analyzer
	Imports   []string
	Linter    string
	Configure func(settings map[string]any) (*analysis.Analyzer, error)
}

// Registry lists every analyzer vxlint can run, by name: six of go vet, two of go-lint, the SA checks of staticcheck and
// the golangci-lint linters of package host.
var Registry = registry()

// Groups names sets of analyzers by the linter that runs them elsewhere.
var Groups = groups()

func registry() map[string]Analyzer {
	r := map[string]Analyzer{
		copylock.Analyzer.Name:     {Analyzer: copylock.Analyzer, Linter: "govet"},
		errorsas.Analyzer.Name:     {Analyzer: errorsas.Analyzer, Imports: []string{"errors"}, Linter: "govet"},
		errstring.Analyzer.Name:    {Analyzer: errstring.Analyzer},
		noskipenv.Analyzer.Name:    {Analyzer: noskipenv.Analyzer, Imports: []string{"testing"}},
		lostcancel.Analyzer.Name:   {Analyzer: lostcancel.Analyzer, Imports: []string{"context"}, Linter: "govet"},
		nilness.Analyzer.Name:      {Analyzer: nilness.Analyzer, Linter: "govet"},
		printf.Analyzer.Name:       {Analyzer: printf.Analyzer, Linter: "govet"},
		unusedresult.Analyzer.Name: {Analyzer: unusedresult.Analyzer, Linter: "govet"},
	}
	for _, l := range host.Linters {
		r[l.Name] = Analyzer{Analyzer: l.Analyzer, Linter: l.Name, Configure: l.Configure}
	}
	for _, a := range staticcheck.Analyzers {
		r[a.Analyzer.Name] = Analyzer{Analyzer: a.Analyzer, Linter: "staticcheck"}
	}
	return r
}

func groups() map[string][]string {
	out := map[string][]string{}
	for n, a := range Registry {
		g := a.Linter
		if g == "" {
			g = "versatile"
		}
		out[g] = append(out[g], n)
	}
	for _, names := range out {
		sort.Strings(names)
	}
	return out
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

// Select returns the analyzers named, a group's analyzers for its name (govet, staticcheck, versatile), all of them for
// "all", or an error naming an unknown one.
func Select(names []string) ([]Analyzer, error) {
	if slices.Contains(names, "all") {
		names = Names()
	}
	var expanded []string
	for _, n := range names {
		if g, ok := Groups[n]; ok {
			expanded = append(expanded, g...)
		} else {
			expanded = append(expanded, n)
		}
	}
	var out []Analyzer
	for _, n := range expanded {
		a, ok := Registry[n]
		if !ok {
			return nil, fmt.Errorf("unknown typed analyzer %q; known: the groups govet, staticcheck and versatile, or one of %s", n, strings.Join(Names(), ", "))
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

// Configure replaces each analyzer that settings names with the one its settings build, and fails on settings for an
// analyzer that is not selected or takes none.
func Configure(as []Analyzer, settings map[string]map[string]any) ([]Analyzer, error) {
	out := slices.Clone(as)
	for name, s := range settings {
		i := slices.IndexFunc(out, func(a Analyzer) bool { return a.Name == name })
		switch {
		case i < 0:
			continue
		case out[i].Configure == nil:
			return nil, fmt.Errorf("typed analyzer %s takes no settings", name)
		}
		a, err := out[i].Configure(s)
		if err != nil {
			return nil, err
		}
		out[i].Analyzer = a
	}
	return out, nil
}
