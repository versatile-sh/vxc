package format

import (
	"slices"

	"github.com/versatile-sh/vxc/fmt/internal/printer"
	vx "github.com/versatile-sh/vxc/parser/ast"
)

type span struct{ from, to uint32 }

// simplifyEdits returns the byte deletions that gofmt -s applies to f: the element types gofmt elides, the len in
// s[a:len(s)] and the blank range variables. ok is false when a rewrite is not a plain deletion.
func simplifyEdits(f *vx.File) (spans []span, ok bool) {
	ok = true
	f.Each(vx.KindGenDecl, func(id vx.NodeID) {
		ok = ok && len(f.GenDecl(id).Specs()) > 0
	})
	if !ok {
		return nil, false
	}
	f.Each(vx.KindCompositeLit, func(id vx.NodeID) {
		t := f.CompositeLit(id).Type()
		var key, elt vx.NodeID
		switch f.Kind[t] {
		case vx.KindArrayType:
			elt = f.ArrayType(t).Elt()
		case vx.KindMapType:
			key, elt = f.MapType(t).Key(), f.MapType(t).Value()
		default:
			return
		}
		for _, x := range f.CompositeLit(id).Elts() {
			if f.Kind[x] == vx.KindKeyValueExpr {
				kv := f.KeyValueExpr(x)
				if key == 0 {
					ok = ok && f.Kind[kv.Key()] != vx.KindCompositeLit
				} else {
					spans = elide(f, key, kv.Key(), spans)
				}
				x = kv.Value()
			}
			spans = elide(f, elt, x, spans)
		}
	})
	f.Each(vx.KindSliceExpr, func(id vx.NodeID) {
		s := f.SliceExpr(id)
		if s.Max() != 0 || s.High() == 0 || f.Kind[s.X()] != vx.KindIdent || f.Kind[s.High()] != vx.KindCallExpr {
			return
		}
		c := f.CallExpr(s.High())
		args := c.Args()
		if len(args) != 1 || c.Ellipsis() != vx.NoTok || f.Kind[c.Fun()] != vx.KindIdent || string(f.Name(f.Ident(c.Fun()).NameID())) != "len" {
			return
		}
		if f.Kind[args[0]] != vx.KindIdent || f.Ident(args[0]).NameID() != f.Ident(s.X()).NameID() {
			return
		}
		spans = append(spans, span{start(f, s.High()), end(f, s.High())})
	})
	f.Each(vx.KindRangeStmt, func(id vx.NodeID) {
		r := f.RangeStmt(id)
		key, val := r.Key(), r.Value()
		keyBlank, valBlank := isBlankIdent(f, key), isBlankIdent(f, val)
		if valBlank && key != 0 && !keyBlank {
			spans = append(spans, span{end(f, key), end(f, val)})
			val = 0
		}
		if keyBlank && (val == 0 || valBlank) {
			spans = append(spans, span{start(f, key), f.TokOff[r.Range()]})
		}
	})
	for _, s := range spans {
		ok = ok && !commentIn(f, s)
	}
	return spans, ok
}

func commentIn(f *vx.File, s span) bool {
	for _, t := range f.Comments {
		if off := f.TokOff[t]; off >= s.from && off < s.to {
			return true
		}
	}
	return false
}

// elide appends the deletions gofmt makes for element x of a literal whose element type is typ.
func elide(f *vx.File, typ, x vx.NodeID, spans []span) []span {
	if f.Kind[x] == vx.KindCompositeLit {
		if t := f.CompositeLit(x).Type(); t != 0 && printer.SameTokens(f, typ, t) {
			spans = append(spans, span{start(f, t), end(f, t)})
		}
		return spans
	}
	if f.Kind[typ] == vx.KindStarExpr && f.Kind[x] == vx.KindUnaryExpr && f.TokKind[f.Tok[x]].Token().String() == "&" {
		inner := f.UnaryExpr(x).X()
		if f.Kind[inner] == vx.KindCompositeLit {
			if t := f.CompositeLit(inner).Type(); t != 0 && printer.SameTokens(f, f.StarExpr(typ).X(), t) {
				spans = append(spans, span{start(f, x), end(f, t)})
			}
		}
	}
	return spans
}

func start(f *vx.File, id vx.NodeID) uint32 { return uint32(printer.Pos(f, id) - 1) }

func end(f *vx.File, id vx.NodeID) uint32 { return uint32(printer.End(f, id) - 1) }

// applySpans returns src without the spans; ok is false when two spans overlap.
func applySpans(src []byte, spans []span) (out []byte, ok bool) {
	slices.SortFunc(spans, func(a, b span) int { return int(a.from) - int(b.from) })
	last := uint32(0)
	for _, s := range spans {
		if s.from < last || s.to < s.from {
			return nil, false
		}
		out = append(out, src[last:s.from]...)
		last = s.to
	}
	return append(out, src[last:]...), true
}
