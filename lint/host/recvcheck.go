package host

import (
	"github.com/raeperd/recvcheck"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func recvcheckLinter(s typedapi.RecvcheckSettings) *analysis.Analyzer {
	return recvcheck.NewAnalyzer(recvcheck.Settings{DisableBuiltin: s.DisableBuiltin, Exclusions: s.Exclusions})
}
