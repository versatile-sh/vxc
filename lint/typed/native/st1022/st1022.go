// Package st1022 is staticcheck's ST1022: the doc comment of an exported variable or constant that does not start
// with its name.
package st1022

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, outside test and generated files, the doc comment of a package-level var or const declaration
// without parentheses that declares one exported name, when it does not start with the name and a space.
var Analyzer = &analysis.Analyzer{
	Name: "ST1022",
	Doc:  "The documentation of an exported variable or constant should start with variable's name",
	URL:  "https://staticcheck.dev/docs/checks/#ST1022",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	for _, f := range pass.Files {
		if check.InTest(pass, f.Pos()) {
			continue
		}
		for _, d := range f.Decls {
			decl, ok := d.(*ast.GenDecl)
			if !ok || decl.Doc == nil || decl.Lparen.IsValid() || (decl.Tok != token.VAR && decl.Tok != token.CONST) {
				continue
			}
			for _, s := range decl.Specs {
				spec := s.(*ast.ValueSpec)
				name := spec.Names[0].Name
				if len(spec.Names) > 1 || !ast.IsExported(name) {
					continue
				}
				text, ok := check.DocText(decl.Doc)
				if !ok {
					continue
				}
				kind := "var"
				if decl.Tok == token.CONST {
					kind = "const"
				}
				if prefix := name + " "; !strings.HasPrefix(text, prefix) {
					r.ReportHandwritten(decl.Doc, fmt.Sprintf(`comment on exported %s %s should be of the form "%s..."`, kind, name, prefix))
				}
			}
		}
	}
	return nil, nil
}
