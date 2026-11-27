// Code generated from github.com/gostaticanalysis/analysisutil@v0.7.1/diagnostic.go; DO NOT EDIT.

package analysisutil

import (
	"go/token"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/analysisutil/comment"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/analysisutil/comment/commentmap"
	"golang.org/x/tools/go/analysis"
)

func ReportWithoutIgnore(pass *analysis.Pass, names ...string) func(analysis.Diagnostic) {
	cmaps, _ := pass.ResultOf[commentmap.Analyzer].(comment.Maps)
	if cmaps == nil {
		cmaps = comment.New(pass.Fset, pass.Files)
	}

	if len(names) == 0 {
		names = []string{pass.Analyzer.Name}
	}

	report := pass.Report

	return func(d analysis.Diagnostic) {
		start := pass.Fset.File(d.Pos).Line(d.Pos)
		end := start
		if d.End != token.NoPos {
			end = pass.Fset.File(d.End).Line(d.End)
		}

		for l := start; l <= end; l++ {
			for _, n := range names {
				if cmaps.IgnoreLine(pass.Fset, l, n) {
					return
				}
			}
		}

		report(d)
	}
}
