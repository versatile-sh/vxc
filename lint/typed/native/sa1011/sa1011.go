// Package sa1011 is staticcheck's SA1011 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1011

import (
	"go/constant"
	"sync"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1011 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1011", "Various methods in the \"strings\" package expect valid UTF-8, but invalid input is provided", checkUTF8CutsetRules)

var checkUTF8CutsetRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"strings.IndexAny":     check,
		"strings.LastIndexAny": check,
		"strings.ContainsAny":  check,
		"strings.Trim":         check,
		"strings.TrimLeft":     check,
		"strings.TrimRight":    check,
	}
})

func check(call *callcheck.Call) {
	arg := call.Args[1]
	if c := callcheck.ExtractConstExpectKind(arg.Value, constant.String); c != nil {
		s := constant.StringVal(c.Value)
		if !utf8.ValidString(s) {
			arg.Invalid("argument is not a valid UTF-8 encoded string")
		}
	}
}
