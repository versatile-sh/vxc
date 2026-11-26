package host

import (
	"errors"
	"strings"

	"github.com/kulti/thelper/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func thelperLinter(s typedapi.ThelperSettings) (*analysis.Analyzer, error) {
	var checks []string
	for prefix, g := range map[string]typedapi.ThelperChecks{"t": s.Test, "b": s.Benchmark, "tb": s.TB, "f": s.Fuzz} {
		for name, on := range map[string]*bool{"first": g.First, "name": g.Name, "begin": g.Begin} {
			if shared.Or(on, true) {
				checks = append(checks, prefix+"_"+name)
			}
		}
	}
	if len(checks) == 0 {
		return nil, errors.New("at least one option must be enabled")
	}
	a := analyzer.NewAnalyzer()
	if err := a.Flags.Set("checks", strings.Join(checks, ",")); err != nil {
		return nil, err
	}
	return a, nil
}
