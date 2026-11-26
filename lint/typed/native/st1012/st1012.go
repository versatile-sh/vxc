// Package st1012 is staticcheck's ST1012: a package-level error variable not named errFoo or ErrFoo.
package st1012

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a package-level variable initialised by a call of errors.New or fmt.Errorf whose name does not
// start with err, or Err when it is exported.
var Analyzer = &analysis.Analyzer{
	Name: "ST1012",
	Doc:  "Poorly chosen name for error variable",
	URL:  "https://staticcheck.dev/docs/checks/#ST1012",
	Run:  run,
}

func reaches(pkg *types.Package) bool {
	switch pkg.Path() {
	case "errors", "fmt":
		return true
	}
	return check.Imports(pkg, "errors") || check.Imports(pkg, "fmt")
}

func newsError(info *types.Info, e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	if name := check.Name(call.Fun); check.Rejects(name != "New" && name != "Errorf") {
		return false
	}
	fn := check.Func(info, call.Fun)
	if fn == nil {
		return false
	}
	switch fn.FullName() {
	case "errors.New", "fmt.Errorf":
		return true
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!reaches(pass.Pkg)) {
		return nil, nil
	}
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				spec := spec.(*ast.ValueSpec)
				if len(spec.Names) != len(spec.Values) {
					continue
				}
				for i, name := range spec.Names {
					if !newsError(pass.TypesInfo, spec.Values[i]) {
						continue
					}
					if pass.Pkg.Path() == "net/http" && strings.HasPrefix(name.Name, "http2err") {
						continue
					}
					prefix := "err"
					if name.IsExported() {
						prefix = "Err"
					}
					if !strings.HasPrefix(name.Name, prefix) {
						pass.Report(analysis.Diagnostic{Pos: name.Pos(), End: name.End(), Message: fmt.Sprintf("error var %s should have name of the form %sFoo", name.Name, prefix)})
					}
				}
			}
		}
	}
	return nil, nil
}
