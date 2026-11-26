// Package st1021 is staticcheck's ST1021: the doc comment of an exported type that does not start with its name.
package st1021

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, outside test and generated files, the doc comment of an exported package-level type that does not
// start with its name and a space, after an optional article; a lone unparenthesized spec takes the declaration's one.
var Analyzer = &analysis.Analyzer{
	Name: "ST1021",
	Doc:  "The documentation of an exported type should start with type's name",
	URL:  "https://staticcheck.dev/docs/checks/#ST1021",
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
			if !ok || decl.Tok != token.TYPE {
				continue
			}
			for _, s := range decl.Specs {
				spec := s.(*ast.TypeSpec)
				if !ast.IsExported(spec.Name.Name) {
					continue
				}
				doc := spec.Doc
				text, ok := check.DocText(doc)
				if !ok {
					if len(decl.Specs) != 1 || decl.Lparen.IsValid() {
						continue
					}
					doc = decl.Doc
					if text, ok = check.DocText(doc); !ok {
						continue
					}
				}
				name := spec.Name.Name + " "
				if strings.HasPrefix(text, name) {
					continue
				}
				for _, article := range [...]string{"A ", "An ", "The "} {
					if strings.HasPrefix(text, article) {
						text = text[len(article):]
						break
					}
				}
				if !strings.HasPrefix(text, name) {
					r.ReportHandwritten(doc, fmt.Sprintf(`comment on exported type %s should be of the form "%s ..." (with optional leading article)`, spec.Name.Name, spec.Name.Name))
				}
			}
		}
	}
	return nil, nil
}
