package host

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/types"
	"reflect"
	"strings"

	"github.com/ashanbrown/forbidigo/v2/forbidigo"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func forbidigoLinter(s typedapi.ForbidigoSettings) (*analysis.Analyzer, error) {
	patterns := make([]string, 0, len(s.Forbid))
	for _, p := range s.Forbid {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(map[string]string{"p": p.Pattern, "pkg": p.Pkg, "msg": p.Msg}); err != nil {
			return nil, err
		}
		patterns = append(patterns, strings.TrimSpace(b.String()))
	}
	l, err := forbidigo.NewLinter(patterns,
		forbidigo.OptionExcludeGodocExamples(shared.Or(s.ExcludeGodocExamples, true)),
		forbidigo.OptionIgnorePermitDirectives(true),
		forbidigo.OptionAnalyzeTypes(s.AnalyzeTypes))
	if err != nil {
		return nil, err
	}
	return &analysis.Analyzer{
		Name:       "forbidigo",
		Doc:        "reports uses of forbidden identifiers, with golangci-lint's forbidigo settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			var info *types.Info
			if s.AnalyzeTypes {
				info = pass.TypesInfo
			}
			nodes := make([]ast.Node, len(pass.Files))
			for i, f := range pass.Files {
				nodes[i] = f
			}
			issues, err := l.RunWithConfig(forbidigo.RunConfig{Fset: pass.Fset, TypesInfo: info}, nodes...)
			if err != nil {
				return nil, err
			}
			for _, i := range issues {
				pass.Report(analysis.Diagnostic{Pos: i.Pos(), Message: i.Details()})
			}
			return struct{}{}, nil
		},
	}, nil
}
