package typed

import (
	"go/types"
	"slices"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/analysis/facts/nilness"
	"github.com/versatile-sh/vxc/tools/staticcheck/analysis/facts/purity"
	"github.com/versatile-sh/vxc/tools/staticcheck/go/ir"
	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck/sa5012"
	"golang.org/x/tools/go/analysis"
)

var (
	buildIR    = purity.Analyzer.Requires[0]
	irFactOnly = []*analysis.Analyzer{purity.Analyzer, nilness.Analysis, sa5012.Analyzer}
	irSkips    sync.Map
	pureStd    = map[string]bool{"errors": true, "fmt": true, "sort": true, "strings": true, "net/http": true, "time": true}
)

var hookIR = sync.OnceFunc(func() {
	ir.SkipBodies = func(pkg *types.Package) func(*types.Func) bool {
		if f, ok := irSkips.Load(pkg); ok {
			return f.(func(*types.Func) bool)
		}
		return nil
	}
})

func (n *node) skipsIR() bool {
	hookIR()
	if pureStd[n.pkg.Path()] {
		return false
	}
	for _, a := range n.run {
		if n.reports[a] {
			return false
		}
		if a != buildIR && slices.Contains(closure(a.Requires), buildIR) && !slices.Contains(irFactOnly, a) {
			return false
		}
	}
	return true
}

func factless(fn *types.Func) bool {
	sig := fn.Signature()
	if sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0 {
		return false
	}
	params, results := sig.Params(), sig.Results()
	for v := range results.Variables() {
		if b, ok := v.Type().Underlying().(*types.Basic); !ok || b.Kind() == types.UnsafePointer {
			return false
		}
	}
	basic := true
	for v := range params.Variables() {
		switch v.Type().Underlying().(type) {
		case *types.Slice, *types.TypeParam, *types.Interface:
			return false
		}
		basic = basic && plain(v.Type())
	}
	return results.Len() == 0 || !basic
}

func plain(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return true
	case *types.Struct:
		for f := range u.Fields() {
			if !plain(f.Type()) {
				return false
			}
		}
		return true
	}
	return false
}
