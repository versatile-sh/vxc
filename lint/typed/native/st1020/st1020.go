// Package st1020 is staticcheck's ST1020: the doc comment of an exported function that does not start with its name.
package st1020

import (
	"fmt"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, outside test and generated files, the doc comment of an exported function, or of an exported
// method of an exported type, that does not start with the name and a space, unless it starts with "Deprecated: ".
var Analyzer = &analysis.Analyzer{
	Name: "ST1020",
	Doc:  "The documentation of an exported function should start with the function's name",
	URL:  "https://staticcheck.dev/docs/checks/#ST1020",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	for _, f := range pass.Files {
		if check.InTest(pass, f.Pos()) {
			continue
		}
		for _, d := range f.Decls {
			decl, ok := d.(*ast.FuncDecl)
			if !ok || decl.Doc == nil || !ast.IsExported(decl.Name.Name) {
				continue
			}
			text, ok := check.DocText(decl.Doc)
			if !ok || strings.HasPrefix(text, "Deprecated: ") {
				continue
			}
			kind := "function"
			if decl.Recv != nil {
				kind = "method"
				if !ast.IsExported(receiver(decl.Recv.List[0].Type).Name) {
					continue
				}
			}
			prefix := decl.Name.Name + " "
			if !strings.HasPrefix(text, prefix) {
				r.ReportHandwritten(decl.Doc, fmt.Sprintf(`comment on exported %s %s should be of the form "%s..."`, kind, decl.Name.Name, prefix))
			}
		}
	}
	return nil, nil
}

func receiver(t ast.Expr) *ast.Ident {
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	switch t := t.(type) {
	case *ast.IndexExpr:
		return t.X.(*ast.Ident)
	case *ast.IndexListExpr:
		return t.X.(*ast.Ident)
	case *ast.Ident:
		return t
	}
	panic(fmt.Sprintf("internal error: unhandled case %T", t))
}
