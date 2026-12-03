// Package sa1015 is staticcheck's SA1015 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: a call to time.Tick
// that leaks its ticker.
package sa1015

import (
	"go/token"
	"go/version"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a call to time.Tick in a function that terminates, outside tests and main-like packages, when the
// standard library predates go1.23.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1015",
	Doc:      "Using 'time.Tick' in a way that will leak. Consider using 'time.NewTicker', and only use 'time.Tick' in tests, commands and endless functions",
	URL:      "https://staticcheck.dev/docs/checks/#SA1015",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		if fn.Pos() == token.NoPos || version.Compare(check.StdlibVersion(pass, fn.Pos()), "go1.23") >= 0 {
			continue
		}
		if mainLike(pass) || check.InTest(pass, fn.Pos()) {
			continue
		}
		for _, block := range fn.Blocks {
			for _, ins := range block.Instrs {
				call, ok := ins.(*ir.Call)
				if !ok || !irutil.IsCallTo(call.Common(), "time.Tick") {
					continue
				}
				if !irutil.Terminates(call.Parent()) {
					continue
				}
				irreport.Report(pass, call, "using time.Tick leaks the underlying ticker, consider using it only in endless functions, tests and the main package, and use time.NewTicker here")
			}
		}
	}
	return nil, nil
}

func mainLike(pass *analysis.Pass) bool {
	if pass.Pkg.Name() == "main" {
		return true
	}
	for _, imp := range pass.Pkg.Imports() {
		if imp.Path() == "github.com/spf13/cobra" {
			return true
		}
	}
	return false
}
