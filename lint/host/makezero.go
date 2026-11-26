package host

import (
	"strconv"

	"github.com/ashanbrown/makezero/v2/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func makezeroLinter(s typedapi.MakezeroSettings) (*analysis.Analyzer, error) {
	a := analyzer.NewAnalyzer()
	if err := a.Flags.Set("always", strconv.FormatBool(s.Always)); err != nil {
		return nil, err
	}
	return a, nil
}
