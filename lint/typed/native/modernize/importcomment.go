// Code generated from golang.org/x/tools@v0.52.0/go/analysis/passes/modernize/importcomment.go; DO NOT EDIT.

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package modernize

import (
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/analysis/analyzerutil"
	"golang.org/x/tools/go/analysis"
)

var importCommentAnalyzer = &analysis.Analyzer{
	Name: "importcomment",
	Doc:  analyzerutil.MustExtractDoc(doc, "importcomment"),
	URL:  "https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/modernize#hdr-Analyzer_importcomment",
	Run:  importcomment,
}

func importcomment(pass *analysis.Pass) (any, error) {

	if pass.Module == nil {
		return nil, nil
	}

	for _, file := range pass.Files {

		pkgEnd := file.Name.End()
		pkgLine := pass.Fset.Position(pkgEnd).Line
		for _, c := range file.Comments {
			if len(c.List) != 1 {
				continue
			}
			if c.Pos() < pkgEnd {
				continue
			}
			commentLine := pass.Fset.Position(c.Pos()).Line
			if commentLine > pkgLine {
				break
			}

			if !isImportComment(c.Text()) {
				continue
			}
			pass.Report(analysis.Diagnostic{
				Pos:     c.Pos(),
				End:     c.End(),
				Message: "canonical import path comment is ignored in module mode",
				SuggestedFixes: []analysis.SuggestedFix{{
					Message: "Remove obsolete import path comment",
					TextEdits: []analysis.TextEdit{{
						Pos: pkgEnd,
						End: c.End(),
					}},
				}},
			})
		}
	}

	return nil, nil
}

func isImportComment(text string) bool {
	text = strings.TrimSpace(text)
	return strings.HasPrefix(text, `import "`) && strings.HasSuffix(text, `"`)
}
