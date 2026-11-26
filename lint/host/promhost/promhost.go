// Package promhost runs promlinter as an analyzer; it is a package of its own because promlinter reads go/ast
// objects, which the typed engine resolves only for the analyzers that name such a reader.
package promhost

import (
	"fmt"
	"go/token"

	"github.com/yeya24/promlinter"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer returns promlinter configured with s, reporting with golangci-lint's message text.
func Analyzer(s typedapi.PromlinterSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "promlinter",
		Doc:  "Check Prometheus metrics naming via promlint.",
		Run: func(pass *analysis.Pass) (any, error) {
			set := promlinter.Setting{Strict: s.Strict, DisabledLintFuncs: s.DisabledLinters}
			for _, is := range promlinter.RunLint(pass.Fset, pass.Files, set) {
				pass.Report(analysis.Diagnostic{Pos: pos(pass, is.Pos), Message: fmt.Sprintf("Metric: %v Error: %v", is.Metric, is.Text)})
			}
			return nil, nil
		},
	}
}

func pos(pass *analysis.Pass, p token.Position) token.Pos {
	for _, f := range pass.Files {
		if tf := pass.Fset.File(f.Pos()); tf != nil && tf.Name() == p.Filename {
			return tf.Pos(p.Offset)
		}
	}
	return token.NoPos
}
