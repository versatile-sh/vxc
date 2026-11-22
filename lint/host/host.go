// Package host runs upstream go/analysis linters under their golangci-lint names, reporting with golangci-lint's
// message text; the typed engine registers them next to its own analyzers.
package host

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"reflect"

	errname "github.com/Antonboom/errname/pkg/analyzer"
	"github.com/charithe/durationcheck"
	"github.com/golangci/asciicheck"
	printffuncname "github.com/golangci/go-printf-func-name/pkg/analyzer"
	"github.com/gordonklaus/ineffassign/pkg/ineffassign"
	"github.com/gostaticanalysis/nilerr"
	"github.com/kisielk/errcheck/errcheck"
	"github.com/sanposhiho/wastedassign/v2"
	"github.com/sivchari/containedctx"
	hostport "github.com/stbenjam/no-sprintf-host-port/pkg/analyzer"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
	"honnef.co/go/tools/unused"
)

// Linter is one hosted golangci-lint linter: the analyzer that reports under its name.
type Linter struct {
	Name     string
	Analyzer *analysis.Analyzer
}

// Linters lists every hosted linter, by golangci-lint name.
var Linters = []Linter{
	named("asciicheck", asciicheck.NewAnalyzer()),
	named("containedctx", containedctx.Analyzer),
	named("durationcheck", durationcheck.Analyzer),
	named("errcheck", errcheckAnalyzer(errcheck.Exclusions{BlankAssignments: true, TypeAssertions: true, Symbols: errcheck.DefaultExcludedSymbols})),
	named("errname", errname.New()),
	named("goprintffuncname", printffuncname.Analyzer),
	named("ineffassign", ineffassign.Analyzer),
	named("nilerr", nilerr.Analyzer),
	named("nosprintfhostport", hostport.Analyzer),
	named("unused", unusedAnalyzer),
	named("wastedassign", wastedassign.Analyzer),
}

func named(name string, a *analysis.Analyzer) Linter {
	if a.Name != name {
		c := *a
		c.Name = name
		a = &c
	}
	return Linter{Name: name, Analyzer: a}
}

var unusedAnalyzer = &analysis.Analyzer{
	Name:       "unused",
	Doc:        "reports unused constants, variables, functions and types, as golangci-lint's unused does with its default settings",
	Requires:   []*analysis.Analyzer{unused.Analyzer.Analyzer},
	ResultType: reflect.TypeFor[struct{}](),
	Run: func(pass *analysis.Pass) (any, error) {
		files := map[string]*token.File{}
		for _, f := range pass.Files {
			tf := pass.Fset.File(f.Pos())
			files[tf.Name()] = tf
		}
		for _, o := range pass.ResultOf[unused.Analyzer.Analyzer].(unused.Result).Unused {
			if tf, ok := files[o.Position.Filename]; ok {
				pass.Report(analysis.Diagnostic{Pos: tf.Pos(o.Position.Offset), Message: o.Kind + " " + o.Name + " is unused"})
			}
		}
		return struct{}{}, nil
	},
}

func errcheckAnalyzer(ex errcheck.Exclusions) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "errcheck",
		Doc:        "reports calls whose error result is dropped, as golangci-lint's errcheck does with its default settings",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			c := errcheck.Checker{Exclusions: ex}
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				pkg := &packages.Package{Fset: pass.Fset, Syntax: []*ast.File{f}, Types: pass.Pkg, TypesInfo: pass.TypesInfo}
				for _, e := range c.CheckPackage(pkg).UncheckedErrors {
					pass.Report(analysis.Diagnostic{Pos: tf.Pos(e.Pos.Offset), Message: uncheckedText(e)})
				}
			}
			return struct{}{}, nil
		},
	}
}

func uncheckedText(e errcheck.UncheckedError) string {
	if e.FuncName == "" {
		return "Error return value is not checked"
	}
	return fmt.Sprintf("Error return value of `%s` is not checked", cmp.Or(e.SelectorName, e.FuncName))
}
