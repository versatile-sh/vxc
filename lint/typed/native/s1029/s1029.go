// Package s1029 is staticcheck's S1029: a range over []rune(s) of a string s, which ranges over the string directly.
package s1029

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/rangerunes"
)

// Analyzer reports a range over []rune(s) of a string s that ranges over s instead.
var Analyzer = &analysis.Analyzer{
	Name: "S1029",
	Doc:  "Range over the string directly",
	URL:  "https://staticcheck.dev/docs/checks/#S1029",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	return rangerunes.Run(pass, "should range over string, not []rune(string)")
}
