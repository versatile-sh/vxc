// Code generated from github.com/gostaticanalysis/analysisutil@v0.7.1/file.go; DO NOT EDIT.

package analysisutil

import (
	"go/ast"
	"go/token"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

func File(pass *analysis.Pass, pos token.Pos) *ast.File {
	for _, f := range pass.Files {
		if f.Pos() <= pos && pos <= f.End() {
			return f
		}
	}
	return nil
}

var genCommentRegexp = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

func IsGeneratedFile(file *ast.File) bool {
	if file == nil || len(file.Comments) == 0 {
		return false
	}
	return genCommentRegexp.MatchString(file.Comments[0].List[0].Text)
}
