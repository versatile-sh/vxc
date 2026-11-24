package host

import (
	"go/token"
	"reflect"
	"sync"

	"github.com/golangci/unconvert"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/packages"
	"mvdan.cc/unparam/check"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func unconvertLinter(s typedapi.UnconvertSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "unconvert",
		Doc:        "reports unnecessary type conversions, with golangci-lint's unconvert settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			files := fileIndex(pass)
			for _, p := range unconvertRun(pass, s) {
				if tf, ok := files[p.Filename]; ok {
					pass.Report(analysis.Diagnostic{Pos: tf.LineStart(p.Line) + token.Pos(p.Column-1), Message: "unnecessary conversion"})
				}
			}
			return struct{}{}, nil
		},
	}
}

var (
	unconvertMu      sync.RWMutex
	unconvertApplied *typedapi.UnconvertSettings
)

func unconvertRun(pass *analysis.Pass, s typedapi.UnconvertSettings) []token.Position {
	for {
		unconvertMu.RLock()
		if unconvertApplied != nil && *unconvertApplied == s {
			defer unconvertMu.RUnlock()
			return unconvert.Run(pass)
		}
		unconvertMu.RUnlock()
		unconvertMu.Lock()
		unconvert.SetFastMath(s.FastMath)
		unconvert.SetSafe(s.Safe)
		unconvertApplied = &s
		unconvertMu.Unlock()
	}
}

func unparamLinter(s typedapi.UnparamSettings) *analysis.Analyzer {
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
