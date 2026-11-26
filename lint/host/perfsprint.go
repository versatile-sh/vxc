package host

import (
	"strconv"

	"github.com/catenacyber/perfsprint/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func perfsprintLinter(s typedapi.PerfsprintSettings) (*analysis.Analyzer, error) {
	a := analyzer.New()
	for name, on := range map[string]bool{
		"integer-format": shared.Or(s.IntegerFormat, true),
		"int-conversion": shared.Or(s.IntConversion, true),
		"error-format":   shared.Or(s.ErrorFormat, true),
		"err-error":      s.ErrError,
		"errorf":         shared.Or(s.Errorf, true),
		"string-format":  shared.Or(s.StringFormat, true),
		"sprintf1":       shared.Or(s.Sprintf1, true),
		"strconcat":      shared.Or(s.Strconcat, true),
		"bool-format":    shared.Or(s.BoolFormat, true),
		"hex-format":     shared.Or(s.HexFormat, true),
		"concat-loop":    shared.Or(s.ConcatLoop, true),
		"loop-other-ops": s.LoopOtherOps,
		"fiximports":     false,
	} {
		if err := a.Flags.Set(name, strconv.FormatBool(on)); err != nil {
			return nil, err
		}
	}
	return a, nil
}
