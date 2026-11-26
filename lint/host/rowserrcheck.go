package host

import (
	"github.com/golangci/rowserrcheck/passes/rowserr"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func rowserrcheckLinter(s typedapi.RowserrcheckSettings) *analysis.Analyzer {
	return rowserr.NewAnalyzer(s.Packages...)
}
