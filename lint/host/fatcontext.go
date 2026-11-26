package host

import (
	"strconv"

	"go.augendre.info/fatcontext/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func fatcontextLinter(s typedapi.FatcontextSettings) (*analysis.Analyzer, error) {
	a := analyzer.NewAnalyzer()
	for name, on := range map[string]bool{
		analyzer.FlagCheckStructPointers:   s.CheckStructPointers,
		analyzer.FlagCheckLoops:            shared.Or(s.CheckLoops, true),
		analyzer.FlagCheckFunctionLiterals: shared.Or(s.CheckFunctionLiterals, true),
	} {
		if err := a.Flags.Set(name, strconv.FormatBool(on)); err != nil {
			return nil, err
		}
	}
	return a, nil
}
