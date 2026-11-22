package host

import (
	"cmp"
	"fmt"
	"go/ast"
	"reflect"

	"github.com/kisielk/errcheck/errcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
)

type errcheckSettings struct {
	CheckTypeAssertions      bool     `json:"check-type-assertions"`
	CheckBlank               bool     `json:"check-blank"`
	DisableDefaultExclusions bool     `json:"disable-default-exclusions"`
	ExcludeFunctions         []string `json:"exclude-functions"`
	Verbose                  bool     `json:"verbose"`
}

func errcheckLinter(s errcheckSettings) *analysis.Analyzer {
	ex := errcheck.Exclusions{BlankAssignments: !s.CheckBlank, TypeAssertions: !s.CheckTypeAssertions}
	if !s.DisableDefaultExclusions {
		ex.Symbols = append(ex.Symbols, errcheck.DefaultExcludedSymbols...)
	}
	ex.Symbols = append(ex.Symbols, s.ExcludeFunctions...)
	return &analysis.Analyzer{
		Name:       "errcheck",
		Doc:        "reports calls whose error result is dropped, with golangci-lint's errcheck settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			c := errcheck.Checker{Exclusions: ex}
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				pkg := &packages.Package{Fset: pass.Fset, Syntax: []*ast.File{f}, Types: pass.Pkg, TypesInfo: pass.TypesInfo}
				for _, e := range c.CheckPackage(pkg).UncheckedErrors {
					pass.Report(analysis.Diagnostic{Pos: tf.Pos(e.Pos.Offset), Message: uncheckedText(e, s.Verbose)})
				}
			}
			return struct{}{}, nil
		},
	}
}

func uncheckedText(e errcheck.UncheckedError, verbose bool) string {
	if e.FuncName == "" {
		return "Error return value is not checked"
	}
	code := cmp.Or(e.SelectorName, e.FuncName)
	if verbose {
		code = e.FuncName
	}
	return fmt.Sprintf("Error return value of `%s` is not checked", code)
}
