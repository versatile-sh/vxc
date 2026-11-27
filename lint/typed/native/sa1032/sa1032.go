// Package sa1032 is staticcheck's SA1032 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1032

import (
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// Analyzer reports what staticcheck's SA1032 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1032", "Wrong order of arguments to 'errors.Is'", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"errors.Is": validateIs,
	}
})

func validateIs(call *callcheck.Call) {
	if len(call.Args) != 2 {
		return
	}

	global := func(arg *callcheck.Argument) *ir.Global {
		v, ok := arg.Value.Value.(*ir.Load)
		if !ok {
			return nil
		}
		g, _ := v.X.(*ir.Global)
		return g
	}

	x, y := call.Args[0], call.Args[1]
	gx := global(x)
	if gx == nil {
		return
	}

	if pkgx := gx.Package().Pkg; pkgx != nil && pkgx.Path() != call.Pass.Pkg.Path() {
		if gy := global(y); gy != nil {
			if pkgy := gy.Package().Pkg; pkgy != nil && pkgy.Path() != call.Pass.Pkg.Path() {
				return
			}
		}

		call.Invalid("arguments have the wrong order")
	}
}
