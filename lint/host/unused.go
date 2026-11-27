package host

import (
	"reflect"

	"github.com/versatile-sh/vxc/tools/staticcheck/unused"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func unusedLinter(s typedapi.UnusedSettings) *analysis.Analyzer {
	d := unusedDefaults
	unused.DefaultOptions = unused.Options{
		FieldWritesAreUses:     shared.Or(s.FieldWritesAreUses, d.FieldWritesAreUses),
		PostStatementsAreReads: s.PostStatementsAreReads,
		ExportedIsUsed:         d.ExportedIsUsed,
		ExportedFieldsAreUsed:  shared.Or(s.ExportedFieldsAreUsed, d.ExportedFieldsAreUsed),
		ParametersAreUsed:      shared.Or(s.ParametersAreUsed, d.ParametersAreUsed),
		LocalVariablesAreUsed:  shared.Or(s.LocalVariablesAreUsed, d.LocalVariablesAreUsed),
		GeneratedIsUsed:        shared.Or(s.GeneratedIsUsed, d.GeneratedIsUsed),
	}
	return unusedAnalyzer
}

var unusedDefaults = unused.DefaultOptions

var unusedAnalyzer = &analysis.Analyzer{
	Name:       "unused",
	Doc:        "reports unused constants, variables, functions, types and fields, in golangci-lint's wording",
	Requires:   []*analysis.Analyzer{unused.Analyzer.Analyzer},
	ResultType: reflect.TypeFor[struct{}](),
	Run: func(pass *analysis.Pass) (any, error) {
		files := fileIndex(pass)
		for _, o := range pass.ResultOf[unused.Analyzer.Analyzer].(unused.Result).Unused {
			if tf, ok := files[o.Position.Filename]; ok {
				pass.Report(analysis.Diagnostic{Pos: tf.Pos(o.Position.Offset), Message: o.Kind + " " + o.Name + " is unused"})
			}
		}
		return struct{}{}, nil
	},
}
