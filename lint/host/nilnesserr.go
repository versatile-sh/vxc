package host

import (
	"github.com/alingse/nilnesserr"
	"golang.org/x/tools/go/analysis"
)

func nilnesserrAnalyzer() *analysis.Analyzer {
	a, err := nilnesserr.NewAnalyzer(nilnesserr.LinterSetting{})
	if err != nil {
		panic(err)
	}
	return a
}
