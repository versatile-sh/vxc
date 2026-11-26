package host

import (
	"regexp"

	"github.com/tetafro/godot"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func godotLinter(s typedapi.GodotSettings) (*analysis.Analyzer, error) {
	settings := godot.Settings{Scope: godot.Scope(s.Scope), Exclude: s.Exclude, Period: shared.Or(s.Period, true), Capital: s.Capital}
	if settings.Scope == "" {
		settings.Scope = godot.DeclScope
	}
	for _, e := range s.Exclude {
		if _, err := regexp.Compile(e); err != nil {
			return nil, err
		}
	}
	return &analysis.Analyzer{
		Name: "godot",
		Doc:  "Check if comments end in a period",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				issues, err := godot.Run(f, pass.Fset, settings)
				if err != nil {
					return nil, err
				}
				tf := pass.Fset.File(f.Pos())
				for _, i := range issues {
					pass.Report(analysis.Diagnostic{Pos: tf.Pos(i.Pos.Offset), Message: i.Message})
				}
			}
			return nil, nil
		},
	}, nil
}
