// Package s1029 is staticcheck's S1029: a range over []rune(s) of a string s, which ranges over the string directly.
package s1029

import (
	"github.com/versatile-sh/vxc/lint/rule"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/rangerunes"
)

// Rule reports a range over []rune(s) of a string s that ranges over s instead.
var Rule = rule.Typed{
	Name: "S1029",
	Doc:  "Range over the string directly",
	URL:  "https://staticcheck.dev/docs/checks/#S1029",
	Run: func(pass *rule.Pass) error {
		_, err := rangerunes.Run(pass.Analysis(), "should range over string, not []rune(string)")
		return err
	},
}

// Analyzer is Rule as the go/analysis analyzer the engine runs.
var Analyzer = Rule.Analyzer()
