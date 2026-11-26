package host

import (
	"fmt"

	"github.com/uudashr/gocognit"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func gocognitLinter(s typedapi.GocognitSettings) (*analysis.Analyzer, error) {
	limit := limitOr(s.MinComplexity, 30)
	return &analysis.Analyzer{
		Name: "gocognit",
		Doc:  "reports functions whose cognitive complexity is above the limit, with golangci-lint's gocognit settings and wording",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				for _, st := range gocognit.ComplexityStats(f, pass.Fset, nil) {
					if st.Complexity > limit {
						pass.Report(analysis.Diagnostic{
							Pos:     tf.Pos(st.Pos.Offset),
							Message: fmt.Sprintf("cognitive complexity %d of func `%s` is high (> %d)", st.Complexity, st.FuncName, limit),
						})
					}
				}
			}
			return nil, nil
		},
	}, nil
}
