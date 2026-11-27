// Package sa6000 is staticcheck's SA6000 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa6000

import (
	"fmt"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports what staticcheck's SA6000 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA6000", "Using 'regexp.Match' or related in a loop, should use 'regexp.Compile'", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"regexp.Match":       check("regexp.Match"),
		"regexp.MatchReader": check("regexp.MatchReader"),
		"regexp.MatchString": check("regexp.MatchString"),
	}
})

func check(name string) callcheck.Check {
	return func(call *callcheck.Call) {
		if callcheck.ExtractConst(call.Args[0].Value) == nil {
			return
		}
		if !isInLoop(call.Instr.Block()) {
			return
		}
		call.Invalid(fmt.Sprintf("calling %s in a loop has poor performance, consider using regexp.Compile", name))
	}
}

func isInLoop(b *ir.BasicBlock) bool {
	sets := irutil.FindLoops(b.Parent())
	for _, set := range sets {
		if set.Has(b) {
			return true
		}
	}
	return false
}
