package host

import (
	exhaustruct "dev.gaijin.team/go/exhaustruct/v4/analyzer"
	exhaustructv5 "dev.gaijin.team/go/exhaustruct/v5/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func exhaustructLinter(s typedapi.ExhaustructSettings) (*analysis.Analyzer, error) {
	return exhaustruct.NewAnalyzer(exhaustruct.Config{
		IncludeRx:              s.Include,
		ExcludeRx:              s.Exclude,
		AllowEmpty:             s.AllowEmpty,
		AllowEmptyRx:           s.AllowEmptyRx,
		AllowEmptyReturns:      s.AllowEmptyReturns,
		AllowEmptyDeclarations: s.AllowEmptyDeclarations,
	})
}

func exhaustructV5Linter(s typedapi.ExhaustructV5Settings) (*analysis.Analyzer, error) {
	a, err := exhaustructv5.NewAnalyzerWithConfig(exhaustructv5.Config{
		EnforcePatterns:            s.EnforcePatterns,
		IgnorePatterns:             s.IgnorePatterns,
		OptionalPatterns:           s.OptionalPatterns,
		AllowEmpty:                 s.AllowEmpty,
		AllowEmptyPatterns:         s.AllowEmptyPatterns,
		AllowEmptyReturns:          s.AllowEmptyReturns,
		AllowEmptyDeclarations:     s.AllowEmptyDeclarations,
		AllowEmptyBlankAssignments: s.AllowEmptyBlankAssignments,
		ExplicitMode:               s.ExplicitMode,
	})
	if err != nil {
		return nil, err
	}
	return named("exhaustruct_v5", a).Analyzer, nil
}
