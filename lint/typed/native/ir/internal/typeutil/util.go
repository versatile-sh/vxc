// Package typeutil holds the type helpers of staticcheck's go/types/typeutil (v0.8.2) that its IR uses, as vxc code.
package typeutil

import (
	"bytes"
	"go/types"
	"sync"
)

var bufferPool = &sync.Pool{
	New: func() any {
		buf := bytes.NewBuffer(nil)
		buf.Grow(64)
		return buf
	},
}

// FuncName returns the full name of f as staticcheck prints it: (*T).M, pkg.F.
func FuncName(f *types.Func) string {

	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	if f.Type() != nil {
		sig := f.Type().(*types.Signature)
		if recv := sig.Recv(); recv != nil {
			buf.WriteByte('(')
			if _, ok := recv.Type().(*types.Interface); ok {
				buf.WriteString("interface")
			} else {
				types.WriteType(buf, recv.Type(), nil)
			}
			buf.WriteByte(')')
			buf.WriteByte('.')
		} else if f.Pkg() != nil {
			writePackage(buf, f.Pkg())
		}
	}
	buf.WriteString(f.Name())
	s := buf.String()
	bufferPool.Put(buf)
	return s
}

func writePackage(buf *bytes.Buffer, pkg *types.Package) {
	if pkg == nil {
		return
	}
	s := pkg.Path()
	if s != "" {
		buf.WriteString(s)
		buf.WriteByte('.')
	}
}
