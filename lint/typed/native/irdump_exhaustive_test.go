//go:build exhaustive

package native_test

import (
	"golang.org/x/tools/go/analysis"
	upir "honnef.co/go/tools/go/ir"

	vxir "github.com/versatile-sh/vxc/lint/typed/native/ir"
)

func init() {
	irModes = append(irModes, irMode{name: "sanity", build: func(pass *analysis.Pass) []*vxir.Function {
		return built(pass, vxir.GlobalDebug|vxir.LazyImports|vxir.SanityCheckFunctions, true)
	}, upstream: func(pass *analysis.Pass) []*upir.Function {
		return builtUpstream(pass, upir.GlobalDebug|upir.LazyImports|upir.SanityCheckFunctions, nil)
	}})
}
