package host

import (
	"path/filepath"
	"reflect"
	"strings"

	"github.com/matoous/godox"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func godoxLinter(s typedapi.GodoxSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "godox",
		Doc:        "reports comments that hold a keyword such as TODO, BUG or FIXME, with golangci-lint's godox settings",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				msgs, err := godox.Run(f, pass.Fset, s.Keywords...)
				if err != nil {
					return nil, err
				}
				file := pass.Fset.File(f.Pos())
				for _, m := range msgs {
					_, text, _ := strings.Cut(m.Message[len(filepath.Clean(m.Pos.Filename)):], ": ")
					pass.Report(analysis.Diagnostic{Pos: file.Pos(m.Pos.Offset) + 1, Message: text})
				}
			}
			return struct{}{}, nil
		},
	}
}
