package host

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/spanhost"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func spancheckLinter() Linter {
	return looseLinter("spancheck", spanhost.Default(), typedapi.DecodeSpancheck, func(s typedapi.SpancheckSettings) (*analysis.Analyzer, error) {
		return spanhost.Analyzer(s), nil
	})
}
