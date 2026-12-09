package full

import (
	"go/token"
	"go/types"
	"maps"
	"slices"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/analysis/facts/nilness"
	"github.com/versatile-sh/vxc/tools/staticcheck/analysis/facts/purity"
	"github.com/versatile-sh/vxc/tools/staticcheck/config"
	"github.com/versatile-sh/vxc/tools/staticcheck/go/ir"
	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck/sa5012"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/typed/analyzer"
	"github.com/versatile-sh/vxc/lint/typed/native"
	vxcnilness "github.com/versatile-sh/vxc/lint/typed/native/facts/nilness"
	vxcpurity "github.com/versatile-sh/vxc/lint/typed/native/facts/purity"
	vxcir "github.com/versatile-sh/vxc/lint/typed/native/ir"
	vxcbuildir "github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	vxcsa5012 "github.com/versatile-sh/vxc/lint/typed/native/sa5012"
	"github.com/versatile-sh/vxc/lint/typed/native/wrapcheck"
)

var ext analyzer.Extension

// Extension is the engine extension every analyzer of Registry carries, for a run that builds its own analyzers.
func Extension() *analyzer.Extension { return &ext }

var installIR sync.Once

func extension(r map[string]analyzer.Analyzer) analyzer.Extension {
	return analyzer.Extension{
		All:               func() []*analysis.Analyzer { return all(r) },
		AwaitingFlip:      func(name string) bool { return slices.Contains(native.AwaitingFlip, name) },
		StaticcheckConfig: config.Analyzer,
		IRBuilders:        []*analysis.Analyzer{purity.Analyzer.Requires[0], vxcbuildir.Analyzer},
		IRFactOnly:        []*analysis.Analyzer{purity.Analyzer, nilness.Analysis, sa5012.Analyzer, vxcpurity.Analyzer, vxcnilness.Analyzer, vxcsa5012.Facts},
		SkipIRBodies: func(skip func(*types.Package) func(*types.Func) bool) {
			installIR.Do(func() {
				ir.SkipBodies = skip
				vxcir.SkipBodies = skip
			})
		},
		ResultNames: analyzer.ResultNames{
			Analyzer: wrapcheck.Analyzer.Name,
			Set: func(pkg *types.Package, named func(*token.FileSet, *types.Func) bool) func() {
				return wrapcheck.SetResultNames(pkg, named)
			},
			RangesOverFunc: wrapcheck.RangesOverFunc,
		},
		ContextcheckScope: host.ContextcheckScope,
	}
}

func all(r map[string]analyzer.Analyzer) []*analysis.Analyzer {
	names := slices.Sorted(maps.Keys(r))
	out := make([]*analysis.Analyzer, 0, len(names))
	for _, n := range names {
		out = append(out, r[n].Analyzer)
	}
	return out
}
