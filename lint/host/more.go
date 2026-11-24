package host

import (
	"go/ast"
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
			for _, pos := range lparens(pass, unconvertRun(pass, s)) {
				pass.Report(analysis.Diagnostic{Pos: pos, Message: "unnecessary conversion"})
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

func lparens(pass *analysis.Pass, hits []token.Position) []token.Pos {
	if len(hits) == 0 {
		return nil
	}
	want := make(map[token.Position]bool, len(hits))
	for _, h := range hits {
		h.Offset = 0
		want[h] = true
	}
	var out []token.Pos
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				p := pass.Fset.Position(c.Lparen)
				p.Offset = 0
				if want[p] {
					out = append(out, c.Lparen)
				}
			}
			return true
		})
	}
	return out
}

func fileIndex(pass *analysis.Pass) map[string]*token.File {
	files := map[string]*token.File{}
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		files[tf.Name()] = tf
	}
	return files
}
