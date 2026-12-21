package host

import (
	"strings"

	"github.com/butuzov/ireturn/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func ireturnLinter(s typedapi.IreturnSettings) (*analysis.Analyzer, error) {
	a := analyzer.NewAnalyzer()
	if err := a.Flags.Set("nonolint", "true"); err != nil {
		return nil, err
	}
	for k, v := range map[string][]string{"allow": s.Allow, "reject": s.Reject} {
		if len(v) == 0 {
			continue
		}
		if err := a.Flags.Set(k, strings.Join(v, ",")); err != nil {
			return nil, err
		}
	}
	return a, nil
}
