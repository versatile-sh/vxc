// Package sa9009 is staticcheck's SA9009: a line comment that would be a compiler directive but for the space after
// its slashes.
package sa9009

import (
	"fmt"
	"strings"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a // comment in the first column whose text, after spaces and tabs, starts with "go:" and a lower
// case letter.
var Analyzer = rule.Typed{
	Name: "SA9009",
	Doc:  "Ineffectual Go compiler directive",
	URL:  "https://staticcheck.dev/docs/checks/#SA9009",
	Run:  run,
}.Analyzer()

func run(pass *rule.Pass) error {
	for _, f := range pass.Files {
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				if !strings.HasPrefix(c.Text, "//") {
					continue
				}
				text := strings.TrimLeft(c.Text[2:], " \t")
				if len(text) == len(c.Text[2:]) || !strings.HasPrefix(text, "go:") {
					continue
				}
				text = text[3:]
				if len(text) == 0 || text[0] < 'a' || text[0] > 'z' {
					continue
				}
				if pass.Fset.PositionFor(c.Pos(), false).Column != 1 {
					continue
				}
				pass.Report(rule.Diagnostic{Pos: c.Pos(), End: c.End(), Message: fmt.Sprintf("ineffectual compiler directive due to extraneous space: %q", c.Text)})
			}
		}
	}
	return nil
}
