package host

import (
	"fmt"

	"golang.org/x/tools/go/analysis"
)

func looseLinter[S any](name string, def *analysis.Analyzer, decode func(map[string]any) (S, error), build func(S) (*analysis.Analyzer, error)) Linter {
	return Linter{Name: name, Analyzer: def, Configure: func(m map[string]any) (*analysis.Analyzer, error) {
		s, err := decode(m)
		if err != nil {
			return nil, err
		}
		return build(s)
	}}
}

func defaultOf[S any](name string, decode func(map[string]any) (S, error), build func(S) (*analysis.Analyzer, error)) *analysis.Analyzer {
	s, err := decode(nil)
	if err == nil {
		var a *analysis.Analyzer
		if a, err = build(s); err == nil {
			return a
		}
	}
	panic(fmt.Sprintf("%s: default settings: %v", name, err))
}
