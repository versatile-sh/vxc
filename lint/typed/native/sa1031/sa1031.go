// Package sa1031 is staticcheck's SA1031 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1031

import (
	"go/constant"
	"go/token"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports what staticcheck's SA1031 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1031", "Overlapping byte slices passed to an encoder", checkEncodeRules)

var checkEncodeRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"encoding/ascii85.Encode":            checkNonOverlappingDstSrc(knowledge.Arg("encoding/ascii85.Encode.dst"), knowledge.Arg("encoding/ascii85.Encode.src")),
		"(*encoding/base32.Encoding).Encode": checkNonOverlappingDstSrc(knowledge.Arg("(*encoding/base32.Encoding).Encode.dst"), knowledge.Arg("(*encoding/base32.Encoding).Encode.src")),
		"(*encoding/base64.Encoding).Encode": checkNonOverlappingDstSrc(knowledge.Arg("(*encoding/base64.Encoding).Encode.dst"), knowledge.Arg("(*encoding/base64.Encoding).Encode.src")),
		"encoding/hex.Encode":                checkNonOverlappingDstSrc(knowledge.Arg("encoding/hex.Encode.dst"), knowledge.Arg("encoding/hex.Encode.src")),
	}
})

func checkNonOverlappingDstSrc(dstArg, srcArg int) callcheck.Check {
	return func(call *callcheck.Call) {
		dst := call.Args[dstArg]
		src := call.Args[srcArg]
		_, dstConst := irutil.Flatten(dst.Value.Value).(*ir.Const)
		_, srcConst := irutil.Flatten(src.Value.Value).(*ir.Const)
		if dstConst || srcConst {
			return
		}
		if dst.Value == src.Value {
			dst.Invalid("overlapping dst and src")
			return
		}
		dstSlice, ok := irutil.Flatten(dst.Value.Value).(*ir.Slice)
		if !ok {
			return
		}
		srcSlice, ok := irutil.Flatten(src.Value.Value).(*ir.Slice)
		if !ok {
			return
		}
		if irutil.Flatten(dstSlice.X) != irutil.Flatten(srcSlice.X) {
			return
		}
		l1 := irutil.Flatten(dstSlice.Low)
		l2 := irutil.Flatten(srcSlice.Low)
		c1, ok1 := l1.(*ir.Const)
		c2, ok2 := l2.(*ir.Const)
		if l1 == l2 || (ok1 && ok2 && constant.Compare(c1.Value, token.EQL, c2.Value)) {
			dst.Invalid("overlapping dst and src")
			return
		}
	}
}
