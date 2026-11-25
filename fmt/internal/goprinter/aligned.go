package goprinter

import (
	"bytes"
	"go/ast"
	"io"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/fmt/internal/align"
)

var aligners = sync.Pool{New: func() any { return new(align.Aligner) }}

func alignTo(output io.Writer, raw []byte) error {
	a := aligners.Get().(*align.Aligner)
	defer aligners.Put(a)
	var dst []byte
	if b, ok := output.(*bytes.Buffer); ok {
		dst = b.AvailableBuffer()
	}
	_, err := output.Write(a.Append(dst, raw))
	return err
}

func (p *printer) shortcutSize(n ast.Node, maxSize int) (int, bool) {
	switch x := n.(type) {
	case *ast.Ident:
		return len(x.Name), true
	case *ast.BasicLit:
		if strings.ContainsAny(x.Value, "\n\f") {
			return maxSize + 1, true
		}
		return len(x.Value), true
	case *ast.KeyValueExpr:
		k := p.nodeSize(x.Key, maxSize)
		if k > maxSize {
			return maxSize + 1, true
		}
		v := p.nodeSize(x.Value, maxSize)
		if v > maxSize {
			return maxSize + 1, true
		}
		return k + len(": ") + v, true
	}
	return 0, false
}
