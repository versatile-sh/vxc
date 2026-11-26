// Package st1019 is staticcheck's ST1019: the same package imported more than once in one file.
package st1019

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the first of the non-blank imports of a file that spell the same path, outside generated files,
// with each later one as related information; unsafe is exempt.
var Analyzer = &analysis.Analyzer{
	Name: "ST1019",
	Doc:  "Importing the same package multiple times",
	URL:  "https://staticcheck.dev/docs/checks/#ST1019",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	for _, f := range pass.Files {
		if check.Rejects(len(f.Imports) < 2) {
			continue
		}
		imports := make(map[string][]*ast.ImportSpec, len(f.Imports))
		for _, imp := range f.Imports {
			if imp.Name != nil && imp.Name.Name == "_" {
				continue
			}
			imports[imp.Path.Value] = append(imports[imp.Path.Value], imp)
		}
		for path, value := range imports {
			if path[1:len(path)-1] == "unsafe" || len(value) < 2 || r.Generated(value[0].Pos()) {
				continue
			}
			related := make([]analysis.RelatedInformation, 0, len(value)-1)
			for _, imp := range value[1:] {
				related = append(related, analysis.RelatedInformation{Pos: imp.Pos(), End: imp.End(), Message: fmt.Sprintf("other import of %s", path)})
			}
			pass.Report(analysis.Diagnostic{Pos: value[0].Pos(), End: value[0].End(), Message: fmt.Sprintf("package %s is being imported more than once", path), Related: related})
		}
	}
	return nil, nil
}
