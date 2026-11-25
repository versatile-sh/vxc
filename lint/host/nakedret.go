package host

import (
	"github.com/alexkohler/nakedret/v2"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const nakedretMaxFuncLines = 30

func nakedretLinter(s typedapi.NakedretSettings) (*analysis.Analyzer, error) {
	limit := uint(nakedretMaxFuncLines)
	if s.MaxFuncLines != nil {
		limit = *s.MaxFuncLines
	}
	return nakedret.NakedReturnAnalyzer(&nakedret.NakedReturnRunner{MaxLength: limit}), nil
}
