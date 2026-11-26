package host

import (
	exhaustruct "dev.gaijin.team/go/exhaustruct/v4/analyzer"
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
