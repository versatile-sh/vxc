package host

import (
	"strconv"

	cyclop "github.com/bkielbasa/cyclop/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var cyclopGate flagGate

func cyclopLinter(s typedapi.CyclopSettings) (*analysis.Analyzer, error) {
	up := cyclop.NewAnalyzer()
	maxComplexity := limitOr(s.MaxComplexity, 10)
	if maxComplexity == 0 {
		maxComplexity = 10
	}
	average := 0.0
	if s.PackageAverage != nil {
		average = *s.PackageAverage
	}
	avg := strconv.FormatFloat(average, 'g', -1, 64)
	apply := setFlags(up, "maxComplexity", itoa(maxComplexity), "packageAverage", avg)
	return &analysis.Analyzer{
		Name: up.Name,
		Doc:  up.Doc,
		Run: func(pass *analysis.Pass) (any, error) {
			return cyclopGate.run(itoa(maxComplexity)+" "+avg, apply, func() (any, error) { return up.Run(pass) })
		},
	}, nil
}
