package host

import (
	"strconv"
	"strings"

	"github.com/Abirdcfly/dupword"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func dupwordLinter(s typedapi.DupwordSettings) (*analysis.Analyzer, error) {
	a := dupword.NewAnalyzer()
	for name, value := range map[string]string{
		"keyword":          strings.Join(s.Keywords, ","),
		"ignore":           strings.Join(s.Ignore, ","),
		"comments-only":    strconv.FormatBool(s.CommentsOnly),
		"skip-raw-strings": strconv.FormatBool(s.SkipRawStrings),
	} {
		if value == "" {
			continue
		}
		if err := a.Flags.Set(name, value); err != nil {
			return nil, err
		}
	}
	return a, nil
}
