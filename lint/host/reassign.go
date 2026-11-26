package host

import (
	"regexp"
	"strings"

	reassign "github.com/curioswitch/go-reassign"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func reassignLinter(s typedapi.ReassignSettings) (*analysis.Analyzer, error) {
	a := reassign.NewAnalyzer()
	if len(s.Patterns) == 0 {
		return a, nil
	}
	pattern := "^(" + strings.Join(s.Patterns, "|") + ")$"
	if _, err := regexp.Compile(pattern); err != nil {
		return nil, err
	}
	if err := a.Flags.Set("pattern", pattern); err != nil {
		return nil, err
	}
	return a, nil
}
