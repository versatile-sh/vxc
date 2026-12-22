package format

import (
	"bytes"

	gofumpt "mvdan.cc/gofumpt/format"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

func (r *fumptCheck) extraMayFire(e gofumpt.Extra) bool {
	if e == (gofumpt.Extra{}) {
		return false
	}
	for i, k := range r.f.Kind {
		id := vx.NodeID(i)
		switch {
		case k == vx.KindFieldList && e.GroupParams && r.groupable(id),
			k == vx.KindReturnStmt && e.ClotheReturns && r.nakedReturn(id),
			k == vx.KindCallExpr && e.BalanceCalls && r.unbalancedCall(id):
			return true
		}
	}
	return false
}

func (r *fumptCheck) groupable(id vx.NodeID) bool {
	f := r.f
	if k := f.Kind[f.Parent(id)]; k == vx.KindStructType || k == vx.KindTypeSpec {
		return false
	}
	list := f.FieldList(id).List()
	for i := 1; i < len(list); i++ {
		a, b := f.Field(list[i-1]), f.Field(list[i])
		if len(a.Names()) == 0 || len(b.Names()) == 0 || r.line(r.pos(list[i-1])) != r.line(r.pos(list[i])) {
			continue
		}
		if f.Kind[a.Type()] == f.Kind[b.Type()] && r.mayPrintAlike(a.Type(), b.Type()) {
			return true
		}
	}
	return false
}

func (r *fumptCheck) mayPrintAlike(a, b vx.NodeID) bool {
	i, iEnd := r.tokenRange(a)
	j, jEnd := r.tokenRange(b)
	for {
		i, j = r.nextWord(i, iEnd), r.nextWord(j, jEnd)
		if i == iEnd || j == jEnd {
			return i == iEnd && j == jEnd
		}
		if !bytes.EqualFold(r.f.TokText(i), r.f.TokText(j)) {
			return false
		}
		i++
		j++
	}
}

func (r *fumptCheck) tokenRange(id vx.NodeID) (lo, hi uint32) {
	return r.tokenAt(r.pos(id)), r.tokenAt(r.end(id))
}

func (r *fumptCheck) tokenAt(pos int) uint32 {
	lo, hi := 0, len(r.f.TokOff)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if int(r.f.TokOff[mid])+1 < pos {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return uint32(lo)
}

func (r *fumptCheck) nextWord(t, end uint32) uint32 {
	for ; t < end; t++ {
		switch r.f.TokKind[t] {
		case scan.Comment, scan.Semicolon, scan.AutoSemi, scan.Comma, scan.Lparen, scan.Rparen:
			continue
		}
		return t
	}
	return end
}

func (r *fumptCheck) nakedReturn(id vx.NodeID) bool {
	f := r.f
	if len(f.ReturnStmt(id).Results()) > 0 {
		return false
	}
	var sign vx.NodeID
	for p := f.Parent(id); p != 0 && sign == 0; p = f.Parent(p) {
		switch f.Kind[p] {
		case vx.KindFuncDecl:
			sign = f.FuncDecl(p).Type()
		case vx.KindFuncLit:
			sign = f.FuncLit(p).Type()
		}
	}
	return sign == 0 || f.FuncType(sign).Results() != 0
}

func (r *fumptCheck) unbalancedCall(id vx.NodeID) bool {
	c := r.f.CallExpr(id)
	args := c.Args()
	if len(args) == 0 {
		return false
	}
	closing := r.tokPos(c.Rparen())
	last := r.end(args[len(args)-1])
	if r.line(r.pos(args[0])) == r.line(r.end(c.Fun())) {
		return false
	}
	return r.line(last) == r.line(closing) || !r.uncommented(last, closing)
}
