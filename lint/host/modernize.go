package host

import (
	"fmt"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/modernize"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func modernizeLinter(s typedapi.ModernizeSettings) (*analysis.Analyzer, error) {
	for _, n := range s.Disable {
		if !slices.ContainsFunc(modernize.Suite, func(a *analysis.Analyzer) bool { return a.Name == n }) {
			return nil, fmt.Errorf("unknown modernize analyzer %q", n)
		}
	}
	var subs, requires []*analysis.Analyzer
	var facts []analysis.Fact
	for _, a := range modernize.Suite {
		if slices.Contains(s.Disable, a.Name) {
			continue
		}
		subs = append(subs, a)
		for _, r := range a.Requires {
			if !slices.Contains(requires, r) {
				requires = append(requires, r)
			}
		}
		facts = append(facts, a.FactTypes...)
	}
	return &analysis.Analyzer{
		Name:       "modernize",
		Doc:        "suggests simplifications that newer Go versions and libraries allow, as golangci-lint's modernize suite",
		Requires:   requires,
		FactTypes:  facts,
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			for _, a := range subs {
				sub := *pass
				sub.Analyzer = a
				sub.Report = func(d analysis.Diagnostic) {
					d.Message = a.Name + ": " + d.Message
					pass.Report(d)
				}
				if _, err := a.Run(&sub); err != nil {
					return nil, fmt.Errorf("%s: %w", a.Name, err)
				}
			}
			return struct{}{}, nil
		},
	}, nil
}
