// Package sa1002 is staticcheck's SA1002 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1002

import (
	"go/constant"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
)

// Analyzer reports what staticcheck's SA1002 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1002", "Invalid format in 'time.Parse'", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"time.Parse": func(call *callcheck.Call) {
			arg := call.Args[knowledge.Arg("time.Parse.layout")]
			if c := callcheck.ExtractConstExpectKind(arg.Value, constant.String); c != nil {
				s := constant.StringVal(c.Value)
				s = strings.ReplaceAll(s, "_", " ")
				s = strings.ReplaceAll(s, "Z", "-")
				_, err := time.Parse(s, s)
				if err != nil {
					arg.Invalid(err.Error())
				}
			}
		},
	}
})
