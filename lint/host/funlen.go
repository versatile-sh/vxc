package host

import (
	"github.com/ultraware/funlen"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func funlenLinter(s typedapi.FunlenSettings) (*analysis.Analyzer, error) {
	ignoreComments := s.IgnoreComments == nil || *s.IgnoreComments
	return funlen.NewAnalyzer(limitOr(s.Lines, 60), limitOr(s.Statements, 40), ignoreComments), nil
}
