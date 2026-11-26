package host

import (
	"strconv"

	"github.com/ldez/usetesting"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func usetestingLinter(s typedapi.UsetestingSettings) (*analysis.Analyzer, error) {
	a := usetesting.NewAnalyzer()
	for name, on := range map[string]bool{
		"oscreatetemp":      shared.Or(s.OSCreateTemp, true),
		"osmkdirtemp":       shared.Or(s.OSMkdirTemp, true),
		"ossetenv":          shared.Or(s.OSSetenv, true),
		"ostempdir":         s.OSTempDir,
		"oschdir":           shared.Or(s.OSChdir, true),
		"contextbackground": s.ContextBackground,
		"contexttodo":       s.ContextTodo,
	} {
		if err := a.Flags.Set(name, strconv.FormatBool(on)); err != nil {
			return nil, err
		}
	}
	return a, nil
}
