// Package sa1017 is staticcheck's SA1017 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1017

import (
	"go/constant"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// Analyzer reports what staticcheck's SA1017 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1017", "Channels used with 'os/signal.Notify' should be buffered", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"os/signal.Notify": func(call *callcheck.Call) {
			arg := call.Args[knowledge.Arg("os/signal.Notify.c")]
			if isUnbufferedChannel(arg.Value) {
				arg.Invalid("the channel used with signal.Notify should be buffered")
			}
		},
	}
})

func isUnbufferedChannel(v callcheck.Value) bool {
	val := v.Value
	if ct, ok := val.(*ir.ChangeType); ok {
		val = ct.X
	}
	mk, ok := val.(*ir.MakeChan)
	if !ok {
		return false
	}
	if k, ok := mk.Size.(*ir.Const); ok && k.Value.Kind() == constant.Int {
		if v, ok := constant.Int64Val(k.Value); ok && v == 0 {
			return true
		}
	}
	return false
}
