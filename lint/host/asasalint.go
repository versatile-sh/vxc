package host

import (
	"github.com/alingse/asasalint"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func asasalintLinter(s typedapi.AsasalintSettings) (*analysis.Analyzer, error) {
	return asasalint.NewAnalyzer(asasalint.LinterSetting{
		Exclude:             s.Exclude,
		NoBuiltinExclusions: !shared.Or(s.UseBuiltinExclusions, true),
	})
}
