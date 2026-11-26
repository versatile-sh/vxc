package host

import (
	"github.com/nakabonne/nestif"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func nestifLinter(s typedapi.NestifSettings) (*analysis.Analyzer, error) {
	limit := limitOr(s.MinComplexity, 5)
	return &analysis.Analyzer{
		Name: "nestif",
		Doc:  "reports if statements with complex nested blocks, with golangci-lint's nestif settings and wording",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				c := nestif.Checker{MinComplexity: limit}
				for _, is := range c.Check(f, pass.Fset) {
					pass.Report(analysis.Diagnostic{Pos: tf.LineStart(tf.Line(tf.Pos(is.Pos.Offset))), Message: is.Message})
				}
			}
			return nil, nil
		},
	}, nil
}
