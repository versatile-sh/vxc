package printer

import (
	"bytes"
	"errors"
	"sort"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

var (
	errUnsupported = errors.New("printer: node kind not printed")
)

const keptOutputBytes = 1 << 20

var unsupportedKinds = []vx.Kind{vx.KindBadExpr, vx.KindBadStmt, vx.KindBadDecl, vx.KindEmptyPath, vx.KindMisplacedAssign}

// Printer prints files one at a time, reusing its buffers; it is not safe for concurrent use.
type Printer struct {
	src source
	out []byte
}

// Print appends to buf what gofmt's printer writes for f, a file vxc_parser parsed with every body and no error; ok is
// false for a file it does not print (a syntax error node).
func (pr *Printer) Print(buf *bytes.Buffer, f *vx.File) (ok bool, err error) {
	raw, ok := pr.run(f)
	if !ok {
		return false, nil
	}
	buf.Write(pr.src.align.Append(buf.AvailableBuffer(), raw))
	return true, nil
}

// Matches reports whether gofmt's printer writes exactly src for f, comparing as it aligns and stopping at the first
// difference; false also covers a file it does not print.
func (pr *Printer) Matches(f *vx.File, src []byte) bool {
	raw, ok := pr.run(f)
	return ok && pr.src.align.Matches(raw, src)
}

func (pr *Printer) run(f *vx.File) (raw []byte, ok bool) {
	if f.Aborted {
		return nil, false
	}
	for _, k := range unsupportedKinds {
		if f.Seen[k>>6]&(1<<(k&63)) != 0 {
			return nil, false
		}
	}
	defer func() {
		if r := recover(); r != nil {
			if e, isErr := r.(error); !isErr || !errors.Is(e, errUnsupported) {
				panic(r)
			}
			raw, ok = nil, false
		}
	}()
	pr.src.reset(f)
	p := newPrinter(0, &pr.src)
	p.output = pr.out[:0]
	p.comments = pr.src.groups
	p.printNode(1)
	p.finish()
	if cap(p.output) <= keptOutputBytes {
		pr.out = p.output
	} else {
		pr.out = nil
	}
	return p.output, true
}

// SameTokens reports whether nodes a and b of f are the same token sequence, which is go/ast structural equality.
func SameTokens(f *vx.File, a, b vx.NodeID) bool {
	s := &source{f: f}
	ta, tb := tokenSpan(f, int(s.start(a))-1, int(s.end(a))-1), tokenSpan(f, int(s.start(b))-1, int(s.end(b))-1)
	if len(ta) != len(tb) {
		return false
	}
	for i := range ta {
		x, y := ta[i], tb[i]
		if f.TokKind[x] != f.TokKind[y] || !bytes.Equal(f.Src[f.TokOff[x]:f.TokEnd[x]], f.Src[f.TokOff[y]:f.TokEnd[y]]) {
			return false
		}
	}
	return true
}

func tokenSpan(f *vx.File, from, to int) []int {
	lo := sort.Search(len(f.TokOff), func(i int) bool { return int(f.TokOff[i]) >= from })
	var out []int
	for i := lo; i < len(f.TokOff) && int(f.TokEnd[i]) <= to; i++ {
		if k := f.TokKind[i]; k != scan.Comment && k != scan.Semicolon && k != scan.AutoSemi {
			out = append(out, i)
		}
	}
	return out
}

// Pos returns the go/ast Pos of node id of f: its first byte's offset plus one, as in a token.File of base 1.
func Pos(f *vx.File, id vx.NodeID) int { return int((&source{f: f}).start(id)) }

// End returns the go/ast End of node id of f, on the scale of Pos.
func End(f *vx.File, id vx.NodeID) int { return int((&source{f: f}).end(id)) }
