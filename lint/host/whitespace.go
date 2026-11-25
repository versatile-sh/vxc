package host

import (
	"github.com/ultraware/whitespace"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func whitespaceLinter(s typedapi.WhitespaceSettings) (*analysis.Analyzer, error) {
	return whitespace.NewAnalyzer(&whitespace.Settings{MultiIf: s.MultiIf, MultiFunc: s.MultiFunc}), nil
}
