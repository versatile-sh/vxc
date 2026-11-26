package host

import (
	"fmt"

	"github.com/fzipp/gocyclo"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const gocycloMinComplexity = 30

func gocycloLinter(s typedapi.GocycloSettings) *analysis.Analyzer {
	limit := gocycloMinComplexity
	if s.MinComplexity != nil {
		limit = *s.MinComplexity
	}
	return &analysis.Analyzer{
		Name: "gocyclo",
		Doc:  "Computes and checks the cyclomatic complexity of functions",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				for _, st := range gocyclo.AnalyzeASTFile(f, pass.Fset, nil) {
					if st.Complexity > limit {
						pass.Report(analysis.Diagnostic{
							Pos:     tf.Pos(st.Pos.Offset),
							Message: fmt.Sprintf("cyclomatic complexity %d of func `%s` is high (> %d)", st.Complexity, st.FuncName, limit),
						})
					}
				}
			}
			return nil, nil
		},
	}
}
