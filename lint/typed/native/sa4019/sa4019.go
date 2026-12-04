// Package sa4019 is staticcheck's SA4019: two identical // +build lines in one file.
package sa4019

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a file, outside generated files, once for each pair of its // +build lines before the package
// clause that list the same terms in any order.
var Analyzer = rule.Typed{
	Name: "SA4019",
	Doc:  "Multiple, identical build constraints in the same file",
	URL:  "https://staticcheck.dev/docs/checks/#SA4019",
	Run:  run,
}.Analyzer()

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	for _, f := range pass.Files {
		constraints := buildTags(f)
		for i, constraint1 := range constraints {
			for j, constraint2 := range constraints {
				if i >= j || !identical(constraint1, constraint2) || r.Generated(f.Pos()) {
					continue
				}
				pass.Report(rule.Diagnostic{Pos: f.Pos(), End: f.Name.End(),
					Message: fmt.Sprintf("identical build constraints %q and %q", strings.Join(constraint1, " "), strings.Join(constraint2, " "))})
			}
		}
	}
	return nil
}

func identical(s1, s2 []string) bool {
	if len(s1) != len(s2) {
		return false
	}
	return slices.Equal(slices.Sorted(slices.Values(s1)), slices.Sorted(slices.Values(s2)))
}

func buildTags(f *ast.File) [][]string {
	cutoff := f.Package
	if f.Doc != nil {
		cutoff = f.Doc.Pos()
	}
	var out [][]string
	for _, cmt := range f.Comments {
		if cmt.Pos() >= cutoff {
			break
		}
		if check.Rejects(!mentionsBuild(cmt)) {
			continue
		}
		for line := range strings.SplitSeq(cmt.Text(), "\n") {
			if rest, ok := strings.CutPrefix(line, "+build "); ok {
				out = append(out, strings.Fields(strings.TrimSpace(rest)))
			}
		}
	}
	return out
}

func mentionsBuild(cmt *ast.CommentGroup) bool {
	for _, c := range cmt.List {
		if strings.Contains(c.Text, "+build ") {
			return true
		}
	}
	return false
}
