// Package sa1024 is staticcheck's SA1024 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1024

import (
	"go/constant"
	"sort"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1024 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1024", "A string cutset contains duplicate characters", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"strings.Trim":      check,
		"strings.TrimLeft":  check,
		"strings.TrimRight": check,
	}
})

func check(call *callcheck.Call) {
	arg := call.Args[1]
	if !isUniqueStringCutset(arg.Value) {
		const MsgNonUniqueCutset = "cutset contains duplicate characters"
		arg.Invalid(MsgNonUniqueCutset)
	}
}

func isUniqueStringCutset(v callcheck.Value) bool {
	if c := callcheck.ExtractConstExpectKind(v, constant.String); c != nil {
		s := constant.StringVal(c.Value)
		rs := runeSlice(s)
		if len(rs) < 2 {
			return true
		}
		sort.Sort(rs)
		for i, r := range rs[1:] {
			if rs[i] == r {
				return false
			}
		}
	}
	return true
}

type runeSlice []rune

func (rs runeSlice) Len() int               { return len(rs) }
func (rs runeSlice) Less(i int, j int) bool { return rs[i] < rs[j] }
func (rs runeSlice) Swap(i int, j int)      { rs[i], rs[j] = rs[j], rs[i] }
