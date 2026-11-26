package host

import (
	"strconv"

	"github.com/manuelarte/embeddedstructfieldcheck/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func embeddedstructfieldcheckLinter(s typedapi.EmbeddedstructfieldcheckSettings) *analysis.Analyzer {
	a := analyzer.NewAnalyzer()
	emptyLine := s.EmptyLine == nil || *s.EmptyLine
	for k, v := range map[string]bool{analyzer.EmptyLineCheck: emptyLine, analyzer.ForbidMutexCheck: s.ForbidMutex} {
		if err := a.Flags.Set(k, strconv.FormatBool(v)); err != nil {
			panic(err)
		}
	}
	return a
}
