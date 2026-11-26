package host

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/golangci/dupl/lib"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

const duplThreshold = 150

func duplLinter(s typedapi.DuplSettings) *analysis.Analyzer {
	threshold := duplThreshold
	if s.Threshold != nil {
		threshold = *s.Threshold
	}
	return &analysis.Analyzer{
		Name: "dupl",
		Doc:  "Detects duplicate fragments of code.",
		Run: func(pass *analysis.Pass) (any, error) {
			files := shared.Sources(pass)
			names := slices.Sorted(maps.Keys(files))
			issues, err := lib.Run(names, threshold)
			if err != nil {
				return nil, err
			}
			for _, i := range issues {
				src, ok := files[i.From.Filename()]
				if !ok {
					continue
				}
				pos := src.Pos(i.From.LineStart(), 1)
				if !pos.IsValid() {
					continue
				}
				pass.Report(analysis.Diagnostic{
					Pos:      pos,
					Category: typedapi.LineOnly,
					Message: fmt.Sprintf("%d-%d lines are duplicate of `%s:%d-%d`", i.From.LineStart(), i.From.LineEnd(),
						relativeToWorkdir(i.To.Filename()), i.To.LineStart(), i.To.LineEnd()),
				})
			}
			return nil, nil
		},
	}
}

func relativeToWorkdir(name string) string {
	wd, err := os.Getwd()
	if err != nil {
		return name
	}
	if rel, err := filepath.Rel(wd, name); err == nil {
		return rel
	}
	return name
}
