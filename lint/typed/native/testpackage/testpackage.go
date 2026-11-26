// Package testpackage is the testpackage analyzer of github.com/maratori/testpackage v1.1.2, owned by vxc: it reports a _test.go
// file whose package does not end in _test, with golangci-lint's testpackage settings.
package testpackage

import (
	"go/ast"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const (
	defaultSkipRegexp    = `(export|internal)_test\.go`
	defaultAllowPackages = "main"
)

// Analyzer is testpackage with golangci-lint's default settings.
var Analyzer = New(typedapi.TestpackageSettings{})

// New returns the analyzer; a nil skip-regexp keeps the default, and allow-packages empty keeps "main".
func New(s typedapi.TestpackageSettings) *analysis.Analyzer {
	skipPattern := defaultSkipRegexp
	if s.SkipRegexp != nil {
		skipPattern = *s.SkipRegexp
	}
	allowPackages := defaultAllowPackages
	if len(s.AllowPackages) > 0 {
		allowPackages = strings.Join(s.AllowPackages, ",")
	}
	return &analysis.Analyzer{
		Name: "testpackage",
		Doc:  "linter that makes you use a separate _test package",
		Run: func(pass *analysis.Pass) (any, error) {
			allowed := strings.Split(allowPackages, ",")
			skipFile, err := regexp.Compile(skipPattern)
			if err != nil {
				return nil, err
			}
			for _, f := range pass.Files {
				fileName := pass.Fset.Position(f.Pos()).Filename
				if !strings.HasSuffix(fileName, "_test.go") || skipFile.MatchString(fileName) {
					continue
				}
				processTestFile(pass, f, allowed)
			}
			return nil, nil
		},
	}
}

// Configure builds the analyzer from the linters.settings.testpackage entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.TestpackageSettings]("testpackage", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func processTestFile(pass *analysis.Pass, f *ast.File, allowedPackages []string) {
	packageName := f.Name.Name
	if slices.Contains(allowedPackages, packageName) {
		return
	}
	if !strings.HasSuffix(packageName, "_test") {
		pass.Reportf(f.Name.Pos(), "package should be `%s_test` instead of `%s`", packageName, packageName)
	}
}
