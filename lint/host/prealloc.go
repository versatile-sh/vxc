package host

import (
	prealloc "github.com/alexkohler/prealloc/pkg"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func preallocLinter(s typedapi.PreallocSettings) *analysis.Analyzer {
	simple, ranges := shared.Or(s.Simple, true), shared.Or(s.RangeLoops, true)
	return &analysis.Analyzer{
		Name: "prealloc",
		Doc:  "Find slice declarations that could potentially be preallocated",
		Run: func(pass *analysis.Pass) (any, error) {
			prealloc.Check(pass, simple, ranges, s.ForLoops)
			return nil, nil
		},
	}
}
