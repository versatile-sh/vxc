package host

import (
	"github.com/yagipy/maintidx"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var maintidxGate flagGate

func maintidxLinter(s typedapi.MaintidxSettings) (*analysis.Analyzer, error) {
	under := itoa(limitOr(s.Under, 20))
	apply := setFlags(maintidx.Analyzer, "under", under)
	return &analysis.Analyzer{
		Name:     maintidx.Analyzer.Name,
		Doc:      maintidx.Analyzer.Doc,
		Requires: maintidx.Analyzer.Requires,
		Run: func(pass *analysis.Pass) (any, error) {
			return maintidxGate.run(under, apply, func() (any, error) { return maintidx.Analyzer.Run(pass) })
		},
	}, nil
}
