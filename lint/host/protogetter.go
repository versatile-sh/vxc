package host

import (
	"github.com/ghostiam/protogetter"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func protogetterLinter(s typedapi.ProtogetterSettings) *analysis.Analyzer {
	return protogetter.NewAnalyzer(&protogetter.Config{
		SkipGeneratedBy:         s.SkipGeneratedBy,
		SkipFiles:               s.SkipFiles,
		SkipAnyGenerated:        s.SkipAnyGenerated,
		ReplaceFirstArgInAppend: s.ReplaceFirstArgInAppend,
	})
}
