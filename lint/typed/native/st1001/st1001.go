// Package st1001 is staticcheck's ST1001: a dot import outside test files.
package st1001

import (
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/config"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports each dot import of a file that is neither a test file nor generated, unless the
// dot_import_whitelist setting lists its path.
var Analyzer = rule.Typed{
	Name:     "ST1001",
	Doc:      "Dot imports are discouraged",
	URL:      "https://staticcheck.dev/docs/checks/#ST1001",
	Requires: []*analysis.Analyzer{config.Analyzer},
	Run:      run,
}.Analyzer()

func run(pass *rule.Pass) error {
	r := check.NewReporter(pass.Analysis())
	for _, f := range pass.Files {
		for _, imp := range f.Imports {
			if imp.Name == nil || imp.Name.Name != "." || check.InTest(pass.Analysis(), f.Pos()) {
				continue
			}
			path := imp.Path.Value
			if slices.Contains(config.For(pass.Analysis()).DotImportWhitelist, path[1:len(path)-1]) {
				continue
			}
			r.ReportHandwritten(imp, "should not use dot imports")
		}
	}
	return nil
}
