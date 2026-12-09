package typed

import (
	"go/types"
	"slices"
	"sync"

	"golang.org/x/tools/go/analysis"
)

var (
	irSkips sync.Map
	pureStd = map[string]bool{"errors": true, "fmt": true, "sort": true, "strings": true, "net/http": true, "time": true}
)

func irSkipFor(pkg *types.Package) func(*types.Func) bool {
	if f, ok := irSkips.Load(pkg); ok {
		return f.(func(*types.Func) bool)
	}
	return nil
}

func (n *node) skipsIR() bool {
	if pureStd[n.pkg.Path()] {
		return false
	}
	for _, a := range n.run {
		if n.reports[a] {
			return false
		}
		if !slices.Contains(n.g.ext.IRBuilders, a) && n.g.buildsIR(a) && !slices.ContainsFunc(n.g.ext.IRFactOnly, func(f *analysis.Analyzer) bool { return f.Name == a.Name }) {
			return false
		}
	}
	return true
}

func (g *graph) buildsIR(a *analysis.Analyzer) bool {
	deps := closure(a.Requires)
	return slices.ContainsFunc(g.ext.IRBuilders, func(b *analysis.Analyzer) bool { return slices.Contains(deps, b) })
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
