// Package whitespace is the whitespace analyzer of github.com/ultraware/whitespace v0.2.0, owned by vxc: it reports
// unnecessary leading and trailing newlines in functions, and optionally in multi-line if statements and functions.
package whitespace

import (
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted whitespace reports with its default settings.
var Analyzer = New(typedapi.WhitespaceSettings{})

// New returns the analyzer with golangci-lint's whitespace settings.
func New(s typedapi.WhitespaceSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "whitespace",
		Doc:              "Whitespace is a linter that checks for unnecessary newlines at the start and end of functions, if, for, etc.",
		RunDespiteErrors: true,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, ".go") {
					continue
				}
				for _, d := range runFile(file, pass.Fset, s) {
					pass.Report(d)
				}
			}
			return nil, nil
		},
	}
}

// Configure builds the analyzer from the linters.settings.whitespace entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.WhitespaceSettings]("whitespace", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}
