package host

import (
	"go/token"
	"reflect"

	"github.com/golangci/unconvert"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/packages"
	"mvdan.cc/unparam/check"
)

type unconvertSettings struct {
	FastMath bool `json:"fast-math"`
	Safe     bool `json:"safe"`
}

func unconvertLinter(s unconvertSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "unconvert",
		Doc:        "reports unnecessary type conversions, with golangci-lint's unconvert settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			unconvert.SetFastMath(s.FastMath)
			unconvert.SetSafe(s.Safe)
			files := fileIndex(pass)
			for _, p := range unconvert.Run(pass) {
				if tf, ok := files[p.Filename]; ok {
					pass.Report(analysis.Diagnostic{Pos: tf.LineStart(p.Line) + token.Pos(p.Column-1), Message: "unnecessary conversion"})
				}
			}
			return struct{}{}, nil
		},
	}
}

type unparamSettings struct {
	CheckExported bool `json:"check-exported"`
}

func unparamLinter(s unparamSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "unparam",
		Doc:        "reports unused function parameters and results, with golangci-lint's unparam settings",
		Requires:   []*analysis.Analyzer{buildssa.Analyzer},
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			c := &check.Checker{}
			c.CheckExportedFuncs(s.CheckExported)
			c.Packages([]*packages.Package{{Fset: pass.Fset, Syntax: pass.Files, Types: pass.Pkg, TypesInfo: pass.TypesInfo}})
			c.ProgramSSA(pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA).Pkg.Prog)
			issues, err := c.Check()
			if err != nil {
				return nil, err
			}
			for _, i := range issues {
				pass.Report(analysis.Diagnostic{Pos: i.Pos(), Message: i.Message()})
			}
			return struct{}{}, nil
		},
	}
}

func fileIndex(pass *analysis.Pass) map[string]*token.File {
	files := map[string]*token.File{}
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		files[tf.Name()] = tf
	}
	return files
}
