package host

import (
	"reflect"

	"golang.org/x/tools/go/analysis"
	"honnef.co/go/tools/unused"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func or(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

func unusedLinter(s typedapi.UnusedSettings) *analysis.Analyzer {
	if s != (typedapi.UnusedSettings{}) {
		d := unused.DefaultOptions
		unused.DefaultOptions = unused.Options{
			FieldWritesAreUses:     or(s.FieldWritesAreUses, d.FieldWritesAreUses),
			PostStatementsAreReads: s.PostStatementsAreReads,
			ExportedIsUsed:         d.ExportedIsUsed,
			ExportedFieldsAreUsed:  or(s.ExportedFieldsAreUsed, d.ExportedFieldsAreUsed),
			ParametersAreUsed:      or(s.ParametersAreUsed, d.ParametersAreUsed),
			LocalVariablesAreUsed:  or(s.LocalVariablesAreUsed, d.LocalVariablesAreUsed),
			GeneratedIsUsed:        or(s.GeneratedIsUsed, d.GeneratedIsUsed),
		}
	}
	return unusedAnalyzer
}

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
