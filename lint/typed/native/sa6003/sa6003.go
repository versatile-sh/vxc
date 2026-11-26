// Package sa6003 is staticcheck's SA6003: a range over []rune(s) of a string s, which ranges over the string directly.
package sa6003

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/rangerunes"
)

// Analyzer reports a range over []rune(s) of a string s that ranges over s instead.
var Analyzer = &analysis.Analyzer{
	Name: "SA6003",
	Doc:  "Converting a string to a slice of runes before ranging over it",
	URL:  "https://staticcheck.dev/docs/checks/#SA6003",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	return rangerunes.Run(pass, "should range over string, not []rune(string)")
}
