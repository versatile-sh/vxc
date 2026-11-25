package printer

import (
	"slices"
	"sort"
	"strings"
	"unsafe"

	"github.com/versatile-sh/vxc/fmt/internal/align"
	vx "github.com/versatile-sh/vxc/parser/ast"
)

type source struct {
	f      *vx.File
	text   string
	groups []commentGroup
	sizes  []int
	walks  []uint8
	starts []uint32
	line   int
	free   []*printer
	flat   []comment
	align  align.Aligner
	work   int
}

func (s *source) subPrinter() *printer {
	n := len(s.free)
	if n == 0 {
		return newPrinter(RawFormat, s)
	}
	p := s.free[n-1]
	s.free = s.free[:n-1]
	*p = printer{
		mode0:     RawFormat,
		file:      s,
		pos:       position{Line: 1, Column: 1},
		out:       position{Line: 1, Column: 1},
		wsbuf:     p.wsbuf[:0],
		output:    p.output[:0],
		cachedPos: -1,
	}
	return p
}

func (s *source) release(p *printer) { s.free = append(s.free, p) }

func (s *source) reset(f *vx.File) {
	s.f, s.text, s.line = f, unsafe.String(unsafe.SliceData(f.Src), len(f.Src)), 0
	s.flat = s.flat[:0]
	for _, t := range f.Comments {
		s.flat = append(s.flat, comment{slash: s.tokPos(t), text: s.commentText(t)})
	}
	s.groups = s.groups[:0]
	for _, g := range f.Groups {
		s.groups = append(s.groups, s.flat[g.Start:g.End:g.End])
	}
	s.work = 0
	s.walks = slices.Grow(s.walks[:0], len(f.Kind))[:len(f.Kind)]
	clear(s.walks)
	s.starts = slices.Grow(s.starts[:0], len(f.Kind))[:len(f.Kind)]
	clear(s.starts)
	s.sizes = slices.Grow(s.sizes[:0], len(f.Kind))[:len(f.Kind)]
	for i := range s.sizes {
		s.sizes[i] = -1
	}
}

func (s *source) commentText(t uint32) string {
	text := s.text[s.f.TokOff[t]:s.f.TokEnd[t]]
	if !strings.Contains(text, "\r") {
		return text
	}
	return s.f.LitText(t)
}

func (s *source) tokPos(t uint32) pos {
	if t == vx.NoTok {
		return 0
	}
	return pos(s.f.TokOff[t]) + 1
}

func (s *source) tokEnd(t uint32) pos { return pos(s.f.TokEnd[t]) + 1 }

func (s *source) tokText(t uint32) string { return s.text[s.f.TokOff[t]:s.f.TokEnd[t]] }

func (s *source) group(g uint32) commentGroup {
	if g == 0 {
		return nil
	}
	return s.groups[g-1]
}

func (s *source) position(x pos) position {
	if x <= 0 {
		return position{}
	}
	off := int(x) - 1
	lines := s.f.Lines
	i := s.line
	if i >= len(lines) || int(lines[i]) > off || i+1 < len(lines) && int(lines[i+1]) <= off {
		if i+2 < len(lines) && int(lines[i+1]) <= off && int(lines[i+2]) > off {
			i++
		} else {
			i = sort.Search(len(lines), func(i int) bool { return int(lines[i]) > off }) - 1
		}
		s.line = i
	}
	return position{Offset: off, Line: i + 1, Column: off - int(lines[i]) + 1}
}

func (s *source) identText(id vx.NodeID) string {
	n := s.f.Ident(id)
	if n.Tok() == vx.NoTok {
		return "_"
	}
	return s.tokText(n.Tok())
}

func (s *source) start(id vx.NodeID) pos {
	f := s.f
	switch f.Kind[id] {
	case vx.KindIdent:
		n := f.Ident(id)
		if n.Tok() == vx.NoTok {
			return pos(n.Pos())
		}
		return s.tokPos(n.Tok())
	case vx.KindFuncLit:
		return s.start(f.FuncLit(id).Type())
	case vx.KindCompositeLit:
		if t := f.CompositeLit(id).Type(); t != 0 {
			return s.start(t)
		}
	case vx.KindSelectorExpr:
		return s.start(f.SelectorExpr(id).X())
	case vx.KindIndexExpr:
		return s.start(f.IndexExpr(id).X())
	case vx.KindIndexListExpr:
		return s.start(f.IndexListExpr(id).X())
	case vx.KindSliceExpr:
		return s.start(f.SliceExpr(id).X())
	case vx.KindTypeAssertExpr:
		return s.start(f.TypeAssertExpr(id).X())
	case vx.KindCallExpr:
		return s.start(f.CallExpr(id).Fun())
	case vx.KindBinaryExpr:
		s.work++
		if int(id) >= len(s.starts) {
			return s.start(f.BinaryExpr(id).X())
		}
		if m := s.starts[id]; m != 0 {
			return pos(m)
		}
		st := s.start(f.BinaryExpr(id).X())
		s.starts[id] = uint32(st)
		return st
	case vx.KindKeyValueExpr:
		return s.start(f.KeyValueExpr(id).Key())
	case vx.KindFuncType:
		n := f.FuncType(id)
		if n.Tok() == vx.NoTok && n.Params() != 0 {
			return s.start(n.Params())
		}
	case vx.KindField:
		n := f.Field(id)
		if names := n.Names(); len(names) > 0 {
			return s.start(names[0])
		}
		if n.Type() != 0 {
			return s.start(n.Type())
		}
		return 0
	case vx.KindFieldList:
		n := f.FieldList(id)
		if n.Tok() == vx.NoTok {
			if l := n.List(); len(l) > 0 {
				return s.start(l[0])
			}
		}
	case vx.KindImportSpec:
		n := f.ImportSpec(id)
		if n.Name() != 0 {
			return s.start(n.Name())
		}
		return s.start(n.Path())
	case vx.KindValueSpec:
		return s.start(f.ValueSpec(id).Names()[0])
	case vx.KindTypeSpec:
		return s.start(f.TypeSpec(id).Name())
	case vx.KindFuncDecl:
		return s.start(f.FuncDecl(id).Type())
	case vx.KindDeclStmt:
		return s.start(f.DeclStmt(id).Decl())
	case vx.KindLabeledStmt:
		return s.start(f.LabeledStmt(id).Label())
	case vx.KindExprStmt:
		return s.start(f.ExprStmt(id).X())
	case vx.KindSendStmt:
		return s.start(f.SendStmt(id).Chan())
	case vx.KindIncDecStmt:
		return s.start(f.IncDecStmt(id).X())
	case vx.KindAssignStmt:
		return s.start(f.AssignStmt(id).Lhs()[0])
	}
	return s.tokPos(f.Tok[id])
}

func (s *source) end(id vx.NodeID) pos {
	f := s.f
	switch f.Kind[id] {
	case vx.KindIdent:
		if t := f.Tok[id]; t != vx.NoTok {
			return s.tokEnd(t)
		}
		return s.start(id) + 1
	case vx.KindBasicLit:
		return s.tokEnd(f.Tok[id])
	case vx.KindEllipsis:
		if e := f.Ellipsis(id).Elt(); e != 0 {
			return s.end(e)
		}
		return s.tokPos(f.Tok[id]) + 3
	case vx.KindFuncLit:
		return s.end(f.FuncLit(id).Body())
	case vx.KindCompositeLit:
		return s.tokPos(f.CompositeLit(id).Rbrace()) + 1
	case vx.KindParenExpr:
		return s.tokPos(f.ParenExpr(id).Rparen()) + 1
	case vx.KindSelectorExpr:
		return s.end(f.SelectorExpr(id).Sel())
	case vx.KindIndexExpr:
		return s.tokPos(f.IndexExpr(id).Rbrack()) + 1
	case vx.KindIndexListExpr:
		return s.tokPos(f.IndexListExpr(id).Rbrack()) + 1
	case vx.KindSliceExpr:
		return s.tokPos(f.SliceExpr(id).Rbrack()) + 1
	case vx.KindTypeAssertExpr:
		return s.tokPos(f.TypeAssertExpr(id).Rparen()) + 1
	case vx.KindCallExpr:
		return s.tokPos(f.CallExpr(id).Rparen()) + 1
	case vx.KindStarExpr:
		return s.end(f.StarExpr(id).X())
	case vx.KindUnaryExpr:
		return s.end(f.UnaryExpr(id).X())
	case vx.KindBinaryExpr:
		return s.end(f.BinaryExpr(id).Y())
	case vx.KindKeyValueExpr:
		return s.end(f.KeyValueExpr(id).Value())
	case vx.KindArrayType:
		return s.end(f.ArrayType(id).Elt())
	case vx.KindStructType:
		return s.end(f.StructType(id).Fields())
	case vx.KindFuncType:
		n := f.FuncType(id)
		if n.Results() != 0 {
			return s.end(n.Results())
		}
		return s.end(n.Params())
	case vx.KindInterfaceType:
		return s.end(f.InterfaceType(id).Methods())
	case vx.KindMapType:
		return s.end(f.MapType(id).Value())
	case vx.KindChanType:
		return s.end(f.ChanType(id).Value())
	case vx.KindField:
		n := f.Field(id)
		if n.Tag() != 0 {
			return s.end(n.Tag())
		}
		if n.Type() != 0 {
			return s.end(n.Type())
		}
		if names := n.Names(); len(names) > 0 {
			return s.end(names[len(names)-1])
		}
		return 0
	case vx.KindFieldList:
		n := f.FieldList(id)
		if c := n.Closing(); c != vx.NoTok {
			return s.tokPos(c) + 1
		}
		if l := n.List(); len(l) > 0 {
			return s.end(l[len(l)-1])
		}
		return 0
	case vx.KindImportSpec:
		return s.end(f.ImportSpec(id).Path())
	case vx.KindValueSpec:
		n := f.ValueSpec(id)
		if v := n.Values(); len(v) > 0 {
			return s.end(v[len(v)-1])
		}
		if n.Type() != 0 {
			return s.end(n.Type())
		}
		names := n.Names()
		return s.end(names[len(names)-1])
	case vx.KindTypeSpec:
		return s.end(f.TypeSpec(id).Type())
	case vx.KindGenDecl:
		n := f.GenDecl(id)
		if r := n.Rparen(); r != vx.NoTok {
			return s.tokPos(r) + 1
		}
		return s.end(n.Specs()[0])
	case vx.KindFuncDecl:
		n := f.FuncDecl(id)
		if n.Body() != 0 {
			return s.end(n.Body())
		}
		return s.end(n.Type())
	case vx.KindDeclStmt:
		return s.end(f.DeclStmt(id).Decl())
	case vx.KindEmptyStmt:
		n := f.EmptyStmt(id)
		if n.Implicit() != 0 {
			return s.tokPos(n.Tok())
		}
		return s.tokPos(n.Tok()) + 1
	case vx.KindLabeledStmt:
		return s.end(f.LabeledStmt(id).Stmt())
	case vx.KindExprStmt:
		return s.end(f.ExprStmt(id).X())
	case vx.KindSendStmt:
		return s.end(f.SendStmt(id).Value())
	case vx.KindIncDecStmt:
		return s.tokPos(f.IncDecStmt(id).Tok()) + 2
	case vx.KindAssignStmt:
		r := f.AssignStmt(id).Rhs()
		return s.end(r[len(r)-1])
	case vx.KindGoStmt:
		return s.end(f.GoStmt(id).Call())
	case vx.KindDeferStmt:
		return s.end(f.DeferStmt(id).Call())
	case vx.KindReturnStmt:
		if r := f.ReturnStmt(id).Results(); len(r) > 0 {
			return s.end(r[len(r)-1])
		}
		return s.tokPos(f.Tok[id]) + 6
	case vx.KindBranchStmt:
		n := f.BranchStmt(id)
		if n.Label() != 0 {
			return s.end(n.Label())
		}
		return s.tokEnd(n.Tok())
	case vx.KindBlockStmt:
		n := f.BlockStmt(id)
		if r := n.Rbrace(); r != vx.NoTok {
			return s.tokPos(r) + 1
		}
		if l := n.List(); len(l) > 0 {
			return s.end(l[len(l)-1])
		}
		return s.tokPos(n.Tok()) + 1
	case vx.KindIfStmt:
		n := f.IfStmt(id)
		if n.Else() != 0 {
			return s.end(n.Else())
		}
		return s.end(n.Body())
	case vx.KindCaseClause:
		n := f.CaseClause(id)
		if b := n.Body(); len(b) > 0 {
			return s.end(b[len(b)-1])
		}
		return s.tokPos(n.Colon()) + 1
	case vx.KindCommClause:
		n := f.CommClause(id)
		if b := n.Body(); len(b) > 0 {
			return s.end(b[len(b)-1])
		}
		return s.tokPos(n.Colon()) + 1
	case vx.KindSwitchStmt:
		return s.end(f.SwitchStmt(id).Body())
	case vx.KindTypeSwitchStmt:
		return s.end(f.TypeSwitchStmt(id).Body())
	case vx.KindSelectStmt:
		return s.end(f.SelectStmt(id).Body())
	case vx.KindForStmt:
		return s.end(f.ForStmt(id).Body())
	case vx.KindRangeStmt:
		return s.end(f.RangeStmt(id).Body())
	}
	return s.tokEnd(f.Tok[id])
}
