package host

import (
	"go/version"
	"strconv"
	"strings"

	"github.com/kunwardeep/paralleltest/pkg/paralleltest"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func paralleltestLinter(s typedapi.ParalleltestSettings) (*analysis.Analyzer, error) {
	build := func(ignoreLoopVar bool) (*analysis.Analyzer, error) {
		a := paralleltest.NewAnalyzer()
		for k, v := range map[string]bool{"i": s.IgnoreMissing, "ignoremissingsubtests": s.IgnoreMissingSubtests, "checkcleanup": s.CheckCleanup, "ignoreloopVar": ignoreLoopVar} {
			if err := a.Flags.Set(k, strconv.FormatBool(v)); err != nil {
				return nil, err
			}
		}
		return a, nil
	}
	loopVar, err := build(false)
	if err != nil {
		return nil, err
	}
	scoped, err := build(true)
	if err != nil {
		return nil, err
	}
	return &analysis.Analyzer{
		Name: "paralleltest",
		Doc:  paralleltest.Doc,
		Run: func(pass *analysis.Pass) (any, error) {
			report := pass.Report
			pass.Report = func(d analysis.Diagnostic) {
				d.Message = strings.TrimRight(d.Message, "\n")
				report(d)
			}
			if v := pass.Pkg.GoVersion(); v == "" || version.Compare(v, "go1.22") >= 0 {
				return scoped.Run(pass)
			}
			return loopVar.Run(pass)
		},
	}, nil
}
