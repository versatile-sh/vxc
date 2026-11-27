package thelper

import (
	"errors"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports the helper functions the hosted thelper reports with its default settings.
var Analyzer = NewAnalyzer()

// Configure builds the analyzer from the linters.settings.thelper entry, enabling the checks its options select.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.ThelperSettings]("thelper", m)
	if err != nil {
		return nil, err
	}
	var checks []string
	for prefix, g := range map[string]typedapi.ThelperChecks{"t": s.Test, "b": s.Benchmark, "tb": s.TB, "f": s.Fuzz} {
		for name, p := range map[string]*bool{"first": g.First, "name": g.Name, "begin": g.Begin} {
			if p == nil || *p {
				checks = append(checks, prefix+"_"+name)
			}
		}
	}
	if len(checks) == 0 {
		return nil, errors.New("at least one option must be enabled")
	}
	a := NewAnalyzer()
	if err := a.Flags.Set("checks", strings.Join(checks, ",")); err != nil {
		return nil, err
	}
	return a, nil
}
