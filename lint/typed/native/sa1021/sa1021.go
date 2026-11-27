// Package sa1021 is staticcheck's SA1021 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1021

import (
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// Analyzer reports what staticcheck's SA1021 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1021", "Using 'bytes.Equal' to compare two 'net.IP'", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"bytes.Equal": func(call *callcheck.Call) {
			if isConvertedFrom(call.Args[knowledge.Arg("bytes.Equal.a")].Value, "net.IP") &&
				isConvertedFrom(call.Args[knowledge.Arg("bytes.Equal.b")].Value, "net.IP") {
				call.Invalid("use net.IP.Equal to compare net.IPs, not bytes.Equal")
			}
		},
	}
})

func isConvertedFrom(v callcheck.Value, typ string) bool {
	change, ok := v.Value.(*ir.ChangeType)
	return ok && types.TypeString(types.Unalias(change.X.Type()), nil) == typ
}
