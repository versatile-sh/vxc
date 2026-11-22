package host

import (
	"go/token"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"honnef.co/go/tools/analysis/facts/directives"
	"honnef.co/go/tools/analysis/facts/generated"
	"honnef.co/go/tools/analysis/lint"
	"honnef.co/go/tools/unused"
)

type unusedSettings struct {
	FieldWritesAreUses     *bool `json:"field-writes-are-uses"`
	PostStatementsAreReads bool  `json:"post-statements-are-reads"`
	ExportedFieldsAreUsed  *bool `json:"exported-fields-are-used"`
	ParametersAreUsed      *bool `json:"parameters-are-used"`
	LocalVariablesAreUsed  *bool `json:"local-variables-are-used"`
	GeneratedIsUsed        *bool `json:"generated-is-used"`
}

func or(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

func unusedLinter(s unusedSettings) *analysis.Analyzer {
	d := unused.DefaultOptions
	opts := unused.Options{
		FieldWritesAreUses:     or(s.FieldWritesAreUses, d.FieldWritesAreUses),
		PostStatementsAreReads: s.PostStatementsAreReads,
		ExportedIsUsed:         d.ExportedIsUsed,
		ExportedFieldsAreUsed:  or(s.ExportedFieldsAreUsed, d.ExportedFieldsAreUsed),
		ParametersAreUsed:      or(s.ParametersAreUsed, d.ParametersAreUsed),
		LocalVariablesAreUsed:  or(s.LocalVariablesAreUsed, d.LocalVariablesAreUsed),
		GeneratedIsUsed:        or(s.GeneratedIsUsed, d.GeneratedIsUsed),
	}
	return &analysis.Analyzer{
		Name:       "unused",
		Doc:        "reports unused constants, variables, functions, types and fields, with golangci-lint's unused settings and wording",
		Requires:   []*analysis.Analyzer{generated.Analyzer, directives.Analyzer},
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			nodes := unused.Graph(pass.Fset, pass.Files, pass.Pkg, pass.TypesInfo, pass.ResultOf[directives.Analyzer].([]lint.Directive), pass.ResultOf[generated.Analyzer].(map[string]generated.Generator), opts)
			var g unused.SerializedGraph
			g.Merge(nodes)
			files := map[string]*token.File{}
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				files[tf.Name()] = tf
			}
			for _, o := range g.Results().Unused {
				if tf, ok := files[o.Position.Filename]; ok {
					pass.Report(analysis.Diagnostic{Pos: tf.Pos(o.Position.Offset), Message: o.Kind + " " + o.Name + " is unused"})
				}
			}
			return struct{}{}, nil
		},
	}
}
