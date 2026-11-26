package host

import (
	"github.com/4meepo/tagalign"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func tagalignLinter(s typedapi.TagalignSettings) *analysis.Analyzer {
	sorted := s.Sort.Or(true)
	opts := []tagalign.Option{tagalign.WithAlign(s.Align.Or(true))}
	if sorted || len(s.Order) > 0 {
		opts = append(opts, tagalign.WithSort(s.Order...))
	}
	if sorted && bool(s.Strict) {
		opts = append(opts, tagalign.WithStrictStyle())
	}
	return tagalign.NewAnalyzer(opts...)
}
