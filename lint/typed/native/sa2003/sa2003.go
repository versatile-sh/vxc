// Package sa2003 is staticcheck's SA2003: deferred Lock right after locking, likely meant to defer Unlock instead.
package sa2003

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a deferred Lock or RLock of a sync.Mutex or sync.RWMutex that follows a call to the same method on
// the same value.
var Analyzer = &analysis.Analyzer{
	Name:     "SA2003",
	Doc:      "Deferred Lock right after locking, likely meant to defer Unlock instead",
	URL:      "https://staticcheck.dev/docs/checks/#SA2003",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

var locks = []string{"(*sync.Mutex).Lock", "(*sync.RWMutex).RLock"}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, block := range fn.Blocks {
			instrs := block.Instrs
			if len(instrs) < 2 {
				continue
			}
			for i, ins := range instrs[:len(instrs)-1] {
				call, ok := ins.(*ir.Call)
				if !ok || !irutil.IsCallToAny(call.Common(), locks...) {
					continue
				}
				next, ok := instrs[i+1].(*ir.Defer)
				if !ok || !irutil.IsCallToAny(&next.Call, locks...) {
					continue
				}
				if call.Common().Args[0] != next.Call.Args[0] {
					continue
				}
				name := shortCallName(call.Common())
				alt := ""
				switch name {
				case "Lock":
					alt = "Unlock"
				case "RLock":
					alt = "RUnlock"
				}
				irreport.Report(pass, next, fmt.Sprintf("deferring %s right after having locked already; did you mean to defer %s?", name, alt))
			}
		}
	}
	return nil, nil
}

func shortCallName(call *ir.CallCommon) string {
	if call.IsInvoke() {
		return ""
	}
	switch v := call.Value.(type) {
	case *ir.Function:
		fn, ok := v.Object().(*types.Func)
		if !ok {
			return ""
		}
		return fn.Name()
	case *ir.Builtin:
		return v.Name()
	}
	return ""
}
