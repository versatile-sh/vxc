package modernize

import (
	"fmt"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer runs every sub-analyzer of the suite, as the modernize linter does with its default settings.
var Analyzer = build(nil)

// Configure builds the linter from the linters.settings.modernize entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.ModernizeSettings]("modernize", m)
	if err != nil {
		return nil, fmt.Errorf("modernize settings: %w", err)
	}
	return build(s.Disable), nil
}

func build(disable []string) *analysis.Analyzer {
	var requires []*analysis.Analyzer
	var facts []analysis.Fact
	subs := Without(disable)
	for _, a := range subs {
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
	}
}

// FactsOnly returns the analyzer that exports the facts of a, a configured modernize, and reports nothing.
func FactsOnly(a *analysis.Analyzer) (*analysis.Analyzer, bool) {
	if a.Name != "modernize" || len(a.FactTypes) != 1 {
		return nil, false
	}
	if _, native := a.FactTypes[0].(*newLike); !native {
		return nil, false
	}
	return &analysis.Analyzer{
		Name:       a.Name,
		Doc:        a.Doc,
		FactTypes:  a.FactTypes,
		ResultType: a.ResultType,
		Run: func(pass *analysis.Pass) (any, error) {
			exportNewLike(pass)
			return struct{}{}, nil
		},
	}, true
}
