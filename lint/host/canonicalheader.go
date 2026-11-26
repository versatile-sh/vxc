package host

import (
	"github.com/golangci/canonicalheader"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func canonicalheaderLinter() Linter {
	def := canonicalheaderAnalyzer(typedapi.CanonicalheaderSettings{UseDefaultExclusions: true})
	return Linter{Name: "canonicalheader", Analyzer: def, Configure: func(m map[string]any) (*analysis.Analyzer, error) {
		s, err := typedapi.DecodeCanonicalheader(m)
		if err != nil {
			return nil, err
		}
		return canonicalheaderAnalyzer(s), nil
	}}
}

func canonicalheaderAnalyzer(s typedapi.CanonicalheaderSettings) *analysis.Analyzer {
	exclusions, useDefault := s.Flags()
	a := canonicalheader.New()
	for name, value := range map[string]string{"exclusions": exclusions, "useDefaultExclusion": useDefault} {
		if err := a.Flags.Set(name, value); err != nil {
			panic(err)
		}
	}
	a.Requires = []*analysis.Analyzer{inspect.Analyzer}
	return a
}
