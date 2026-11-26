package host

import (
	"strconv"
	"strings"

	"github.com/Antonboom/nilnil/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func nilnilLinter(s typedapi.NilnilSettings) (*analysis.Analyzer, error) {
	a := analyzer.New()
	for name, v := range map[string]string{
		"only-two":        strconv.FormatBool(shared.Or(s.OnlyTwo, true)),
		"detect-opposite": strconv.FormatBool(s.DetectOpposite),
		"checked-types":   strings.Join(s.CheckedTypes, ","),
	} {
		if err := a.Flags.Set(name, v); err != nil {
			return nil, err
		}
	}
	return a, nil
}
