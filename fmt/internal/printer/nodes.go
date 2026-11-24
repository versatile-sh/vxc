// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package printer

import (
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/fmt/internal/align"
	vx "github.com/versatile-sh/vxc/parser/ast"
)

func (p *printer) linebreak(line, least int, ws whiteSpace, newSection bool) (nbreaks int) {
	n := max(nlimit(line-p.pos.Line), least)
	if n > 0 {
		p.print(ws)
		if newSection {
			p.print(formfeed)
			n--
			nbreaks = 2
		}
		nbreaks += n
		for ; n > 0; n-- {
			p.print(newline)
		}
	}
	return nbreaks
}

func (p *printer) setComment(g commentGroup) {
	if g == nil || !p.useNodeComments {
		return
	}
	if p.comments == nil {
		p.comments = make([]commentGroup, 1)
	} else if p.cindex < len(p.comments) {
		p.flush(p.posFor(g[0].slash), token.ILLEGAL)
		p.comments = p.comments[0:1]
	}
	p.comments[0] = g
	p.cindex = 0
	if p.commentOffset == infinity {
		p.nextComment()
	}
}

func (p *printer) f() *vx.File { return p.file.f }

func (p *printer) start(id vx.NodeID) pos { return p.file.start(id) }

func (p *printer) end(id vx.NodeID) pos { return p.file.end(id) }

func (p *printer) tok(t uint32) pos { return p.file.tokPos(t) }

func (p *printer) op(t uint32) token.Token { return p.f().TokKind[t].Token() }

func (p *printer) kind(id vx.NodeID) vx.Kind { return p.f().Kind[id] }

type exprListMode uint

const (
	commaTerm exprListMode = 1 << iota
	noIndent
)

func (p *printer) identList(list []vx.NodeID, indent bool) {
	var mode exprListMode
	if !indent {
		mode = noIndent
	}
	p.exprList(0, list, 1, mode, 0)
}

func (p *printer) exprList(prev0 pos, list []vx.NodeID, depth int, mode exprListMode, next0 pos) {
	if len(list) == 0 {
		return
	}
	prev := p.posFor(prev0)
	next := p.posFor(next0)
	line := p.lineFor(p.start(list[0]))
	endLine := p.lineFor(p.end(list[len(list)-1]))
	if prev.IsValid() && prev.Line == line && line == endLine {
		for i, x := range list {
			if i > 0 {
				p.setPos(p.start(x))
				p.print(token.COMMA, blank)
			}
			p.expr0(x, depth)
		}
		return
	}
	ws := ignore
	if mode&noIndent == 0 {
		ws = indent
	}
	prevBreak := -1
	if prev.IsValid() && prev.Line < line && p.linebreak(line, 0, ws, true) > 0 {
		ws = ignore
		prevBreak = 0
	}
	size := 0
	log2sum := 0.0
	count := 0
	prevLine := prev.Line
	for i, x := range list {
		line = p.lineFor(p.start(x))
		useFF := true
		prevSize := size
		const infinity = 1e6
		isPair := p.kind(x) == vx.KindKeyValueExpr
		size = 0
		if prev.IsValid() && next.IsValid() {
			if size = p.nodeSize(x, infinity); size > infinity {
				size = 0
			} else if isPair {
				size = p.nodeSize(p.f().KeyValueExpr(x).Key(), infinity)
			}
		}
		if prevSize > 0 && size > 0 {
			const smallSize = 40
			if count == 0 || prevSize <= smallSize && size <= smallSize {
				useFF = false
			} else {
				const r = 2.5
				geomean := exp2ish(log2sum / float64(count))
				ratio := float64(size) / geomean
				useFF = r*ratio <= 1 || r <= ratio
			}
		}
		needsLinebreak := 0 < prevLine && prevLine < line
		if i > 0 {
			if !needsLinebreak {
				p.setPos(p.start(x))
			}
			p.print(token.COMMA)
			needsBlank := true
			if needsLinebreak {
				nbreaks := p.linebreak(line, 0, ws, useFF || prevBreak+1 < i)
				if nbreaks > 0 {
					ws = ignore
					prevBreak = i
					needsBlank = false
				}
				if nbreaks > 1 {
					log2sum = 0
					count = 0
				}
			}
			if needsBlank {
				p.print(blank)
			}
		}
		if len(list) > 1 && isPair && size > 0 && needsLinebreak {
			pair := p.f().KeyValueExpr(x)
			p.expr(pair.Key())
			p.setPos(p.tok(pair.Tok()))
			p.print(token.COLON, vtab)
			p.expr(pair.Value())
		} else {
			p.expr0(x, depth)
		}
		if size > 0 {
			log2sum += log2ish(float64(size))
			count++
		}
		prevLine = line
	}
	if mode&commaTerm != 0 && next.IsValid() && p.pos.Line < next.Line {
		p.print(token.COMMA)
		if ws == ignore && mode&noIndent == 0 {
			p.print(unindent)
		}
		p.print(formfeed)
		return
	}
	if ws == ignore && mode&noIndent == 0 {
		p.print(unindent)
	}
}

type paramMode int

const (
	funcParam paramMode = iota
	funcTParam
	typeTParam
)

func (p *printer) parameters(fields vx.NodeID, mode paramMode) {
	fl := p.f().FieldList(fields)
	openTok, closeTok := token.LPAREN, token.RPAREN
	if mode != funcParam {
		openTok, closeTok = token.LBRACK, token.RBRACK
	}
	opening := p.tok(fl.Tok())
	p.setPos(opening)
	p.print(openTok)
	list := fl.List()
	if len(list) > 0 {
		prevLine := p.lineFor(opening)
		ws := indent
		for i, par := range list {
			parLineBeg := p.lineFor(p.start(par))
			parLineEnd := p.lineFor(p.end(par))
			needsLinebreak := 0 < prevLine && prevLine < parLineBeg
			if i > 0 {
				if !needsLinebreak {
					p.setPos(p.start(par))
				}
				p.print(token.COMMA)
			}
			if needsLinebreak && p.linebreak(parLineBeg, 0, ws, true) > 0 {
				ws = ignore
			} else if i > 0 {
				p.print(blank)
			}
			field := p.f().Field(par)
			if names := field.Names(); len(names) > 0 {
				p.identList(names, ws == indent)
				p.print(blank)
			}
			p.expr(p.stripParensAlways(field.Type()))
			prevLine = parLineEnd
		}
		closing := p.tok(fl.Closing())
		if cl := p.lineFor(closing); 0 < prevLine && prevLine < cl {
			p.print(token.COMMA)
			p.linebreak(cl, 0, ignore, true)
		} else if mode == typeTParam && p.numFields(fields) == 1 && p.combinesWithName(p.stripParensAlways(p.f().Field(list[0]).Type())) {
			p.print(token.COMMA)
		}
		if ws == ignore {
			p.print(unindent)
		}
	}
	p.setPos(p.tok(fl.Closing()))
	p.print(closeTok)
}

func (p *printer) numFields(fields vx.NodeID) int {
	if fields == 0 {
		return 0
	}
	n := 0
	for _, g := range p.f().FieldList(fields).List() {
		m := len(p.f().Field(g).Names())
		if m == 0 {
			m = 1
		}
		n += m
	}
	return n
}

func (p *printer) combinesWithName(x vx.NodeID) bool {
	f := p.f()
	switch f.Kind[x] {
	case vx.KindStarExpr:
		return !p.isTypeElem(f.StarExpr(x).X())
	case vx.KindBinaryExpr:
		return p.combinesWithName(f.BinaryExpr(x).X()) && !p.isTypeElem(f.BinaryExpr(x).Y())
	case vx.KindParenExpr:
		return !p.isTypeElem(f.ParenExpr(x).X())
	}
	return false
}

func (p *printer) isTypeElem(x vx.NodeID) bool {
	f := p.f()
	switch f.Kind[x] {
	case vx.KindArrayType, vx.KindStructType, vx.KindFuncType, vx.KindInterfaceType, vx.KindMapType, vx.KindChanType:
		return true
	case vx.KindUnaryExpr:
		return p.op(f.Tok[x]) == token.TILDE
	case vx.KindBinaryExpr:
		return p.isTypeElem(f.BinaryExpr(x).X()) || p.isTypeElem(f.BinaryExpr(x).Y())
	case vx.KindParenExpr:
		return p.isTypeElem(f.ParenExpr(x).X())
	}
	return false
}

func (p *printer) signature(sig vx.NodeID) {
	ft := p.f().FuncType(sig)
	if ft.TypeParams() != 0 {
		p.parameters(ft.TypeParams(), funcTParam)
	}
	if ft.Params() != 0 {
		p.parameters(ft.Params(), funcParam)
	} else {
		p.print(token.LPAREN, token.RPAREN)
	}
	res := ft.Results()
	n := p.numFields(res)
	if n > 0 {
		p.print(blank)
		list := p.f().FieldList(res).List()
		if n == 1 && len(p.f().Field(list[0]).Names()) == 0 {
			p.expr(p.stripParensAlways(p.f().Field(list[0]).Type()))
			return
		}
		p.parameters(res, funcParam)
	}
}

func (p *printer) identListSize(list []vx.NodeID, maxSize int) (size int) {
	for i, x := range list {
		if i > 0 {
			size += len(", ")
		}
		size += utf8.RuneCountInString(p.file.identText(x))
		if size >= maxSize {
			break
		}
	}
	return size
}

func (p *printer) isOneLineFieldList(list []vx.NodeID) bool {
	if len(list) != 1 {
		return false
	}
	f := p.f().Field(list[0])
	if f.Tag() != 0 || f.Comment() != 0 {
		return false
	}
	const maxSize = 30
	namesSize := p.identListSize(f.Names(), maxSize)
	if namesSize > 0 {
		namesSize = 1
	}
	typeSize := p.nodeSize(f.Type(), maxSize)
	return namesSize+typeSize <= maxSize
}

func (p *printer) fieldList(fields vx.NodeID, isStruct bool) {
	if p.failed {
		return
	}
	fl := p.f().FieldList(fields)
	lbrace := p.tok(fl.Tok())
	list := fl.List()
	rbrace := p.tok(fl.Closing())
	hasComments := p.commentBefore(p.posFor(rbrace))
	srcIsOneLine := lbrace.IsValid() && rbrace.IsValid() && p.lineFor(lbrace) == p.lineFor(rbrace)
	if !hasComments && srcIsOneLine {
		if len(list) == 0 {
			p.setPos(lbrace)
			p.print(token.LBRACE)
			p.setPos(rbrace)
			p.print(token.RBRACE)
			return
		} else if p.isOneLineFieldList(list) {
			p.setPos(lbrace)
			p.print(token.LBRACE, blank)
			f := p.f().Field(list[0])
			if isStruct {
				for i, x := range f.Names() {
					if i > 0 {
						p.print(token.COMMA, blank)
					}
					p.expr(x)
				}
				if len(f.Names()) > 0 {
					p.print(blank)
				}
				p.expr(f.Type())
			} else {
				if names := f.Names(); len(names) > 0 {
					p.expr(names[0])
					p.signature(f.Type())
				} else {
					p.expr(f.Type())
				}
			}
			p.print(blank)
			p.setPos(rbrace)
			p.print(token.RBRACE)
			return
		}
	}
	p.print(blank)
	p.setPos(lbrace)
	p.print(token.LBRACE, indent)
	if hasComments || len(list) > 0 {
		p.print(formfeed)
	}
	if isStruct {
		sep := vtab
		if len(list) == 1 {
			sep = blank
		}
		var line int
		for i, x := range list {
			f := p.f().Field(x)
			if i > 0 {
				p.linebreak(p.lineFor(p.start(x)), 1, ignore, p.linesFrom(line) > 0)
			}
			extraTabs := 0
			p.setComment(p.file.group(f.Doc()))
			p.recordLine(&line)
			if names := f.Names(); len(names) > 0 {
				p.identList(names, false)
				p.print(sep)
				p.expr(f.Type())
				extraTabs = 1
			} else {
				p.expr(f.Type())
				extraTabs = 2
			}
			if f.Tag() != 0 {
				if len(f.Names()) > 0 && sep == vtab {
					p.print(sep)
				}
				p.print(sep)
				p.expr(f.Tag())
				extraTabs = 0
			}
			if f.Comment() != 0 {
				for ; extraTabs > 0; extraTabs-- {
					p.print(sep)
				}
				p.setComment(p.file.group(f.Comment()))
			}
		}
	} else {
		var line int
		for i, x := range list {
			f := p.f().Field(x)
			if i > 0 {
				p.linebreak(p.lineFor(p.start(x)), 1, ignore, p.linesFrom(line) > 0)
			}
			p.setComment(p.file.group(f.Doc()))
			p.recordLine(&line)
			if names := f.Names(); len(names) > 0 {
				p.expr(names[0])
				p.signature(f.Type())
			} else {
				p.expr(f.Type())
			}
			p.setComment(p.file.group(f.Comment()))
		}
	}
	p.print(unindent, formfeed)
	p.setPos(rbrace)
	p.print(token.RBRACE)
}

func (p *printer) binOp(x vx.NodeID) token.Token { return p.op(p.f().Tok[x]) }

const (
	walkDone = 1 << 7
	walkHas4 = 1 << 6
	walkHas5 = 1 << 5
	walkProb = 1<<3 - 1
)

func (p *printer) walkBinary(e vx.NodeID) (has4, has5 bool, maxProblem int) {
	memo := &p.file.walks[e]
	if m := *memo; m&walkDone != 0 {
		return m&walkHas4 != 0, m&walkHas5 != 0, int(m & walkProb)
	}
	p.file.work++
	defer func() {
		m := uint8(walkDone | maxProblem)
		if has4 {
			m |= walkHas4
		}
		if has5 {
			m |= walkHas5
		}
		*memo = m
	}()
	f := p.f()
	eop := p.binOp(e)
	switch eop.Precedence() {
	case 4:
		has4 = true
	case 5:
		has5 = true
	}
	b := f.BinaryExpr(e)
	if l := b.X(); f.Kind[l] == vx.KindBinaryExpr && p.binOp(l).Precedence() >= eop.Precedence() {
		h4, h5, mp := p.walkBinary(l)
		has4 = has4 || h4
		has5 = has5 || h5
		maxProblem = max(maxProblem, mp)
	}
	r := b.Y()
	switch f.Kind[r] {
	case vx.KindBinaryExpr:
		if p.binOp(r).Precedence() <= eop.Precedence() {
			break
		}
		h4, h5, mp := p.walkBinary(r)
		has4 = has4 || h4
		has5 = has5 || h5
		maxProblem = max(maxProblem, mp)
	case vx.KindStarExpr:
		if eop == token.QUO {
			maxProblem = 5
		}
	case vx.KindUnaryExpr:
		switch eop.String() + p.binOp(r).String() {
		case "/*", "&&", "&^":
			maxProblem = 5
		case "++", "--":
			maxProblem = max(maxProblem, 4)
		}
	}
	return has4, has5, maxProblem
}

func (p *printer) cutoff(e vx.NodeID, depth int) int {
	has4, has5, maxProblem := p.walkBinary(e)
	if maxProblem > 0 {
		return maxProblem + 1
	}
	if has4 && has5 {
		if depth == 1 {
			return 5
		}
		return 4
	}
	if depth == 1 {
		return 6
	}
	return 4
}

func (p *printer) diffPrec(x vx.NodeID, prec int) int {
	if p.kind(x) != vx.KindBinaryExpr || prec != p.binOp(x).Precedence() {
		return 1
	}
	return 0
}

func reduceDepth(depth int) int { return max(depth-1, 1) }

func (p *printer) binaryExpr(x vx.NodeID, prec1, cutoff, depth int) {
	b := p.f().BinaryExpr(x)
	op := p.binOp(x)
	prec := op.Precedence()
	if prec < prec1 {
		p.print(token.LPAREN)
		p.expr0(x, reduceDepth(depth))
		p.print(token.RPAREN)
		return
	}
	printBlank := prec < cutoff
	ws := indent
	p.expr1(b.X(), prec, depth+p.diffPrec(b.X(), prec))
	if printBlank {
		p.print(blank)
	}
	xline := p.pos.Line
	yline := p.lineFor(p.start(b.Y()))
	p.setPos(p.tok(b.Tok()))
	p.print(op)
	if xline != yline && xline > 0 && yline > 0 {
		if p.linebreak(yline, 1, ws, true) > 0 {
			ws = ignore
			printBlank = false
		}
	}
	if printBlank {
		p.print(blank)
	}
	p.expr1(b.Y(), prec+1, depth+1)
	if ws == ignore {
		p.print(unindent)
	}
}

func (p *printer) ident(x vx.NodeID) { p.printWord(p.file.identText(x), token.IDENT, false) }

func (p *printer) basicLit(x vx.NodeID) {
	t := p.f().Tok[x]
	kind := p.op(t)
	p.printWord(normalizedNumber(kind, p.file.commentText(t)), kind, true)
}

func (p *printer) expr1(x vx.NodeID, prec1, depth int) {
	if p.failed {
		return
	}
	f := p.f()
	p.setPos(p.start(x))
	switch f.Kind[x] {
	case vx.KindIdent:
		p.ident(x)
	case vx.KindBinaryExpr:
		p.binaryExpr(x, prec1, p.cutoff(x, max(depth, 1)), max(depth, 1))
	case vx.KindKeyValueExpr:
		n := f.KeyValueExpr(x)
		p.expr(n.Key())
		p.setPos(p.tok(n.Tok()))
		p.print(token.COLON, blank)
		p.expr(n.Value())
	case vx.KindStarExpr:
		const prec = token.UnaryPrec
		if prec < prec1 {
			p.print(token.LPAREN, token.MUL)
			p.expr(f.StarExpr(x).X())
			p.print(token.RPAREN)
		} else {
			p.print(token.MUL)
			p.expr(f.StarExpr(x).X())
		}
	case vx.KindUnaryExpr:
		const prec = token.UnaryPrec
		if prec < prec1 {
			p.print(token.LPAREN)
			p.expr(x)
			p.print(token.RPAREN)
		} else {
			op := p.binOp(x)
			p.print(op)
			if op == token.RANGE {
				p.print(blank)
			}
			p.expr1(f.UnaryExpr(x).X(), prec, depth)
		}
	case vx.KindBasicLit:
		p.basicLit(x)
	case vx.KindFuncLit:
		n := f.FuncLit(x)
		p.setPos(p.start(n.Type()))
		p.print(token.FUNC)
		startCol := p.out.Column - len("func")
		p.signature(n.Type())
		p.funcBody(p.distanceFrom(p.start(n.Type()), startCol), blank, n.Body())
	case vx.KindParenExpr:
		n := f.ParenExpr(x)
		if f.Kind[n.X()] == vx.KindParenExpr {
			p.expr0(n.X(), depth)
		} else {
			p.print(token.LPAREN)
			p.expr0(n.X(), reduceDepth(depth))
			p.setPos(p.tok(n.Rparen()))
			p.print(token.RPAREN)
		}
	case vx.KindSelectorExpr:
		p.selectorExpr(x, depth, false)
	case vx.KindTypeAssertExpr:
		n := f.TypeAssertExpr(x)
		p.expr1(n.X(), token.HighestPrec, depth)
		p.print(token.PERIOD)
		p.setPos(p.tok(n.Tok()))
		p.print(token.LPAREN)
		if n.Type() != 0 {
			p.expr(n.Type())
		} else {
			p.print(token.TYPE)
		}
		p.setPos(p.tok(n.Rparen()))
		p.print(token.RPAREN)
	case vx.KindIndexExpr:
		n := f.IndexExpr(x)
		p.expr1(n.X(), token.HighestPrec, 1)
		p.setPos(p.tok(n.Tok()))
		p.print(token.LBRACK)
		p.expr0(n.Index(), depth+1)
		p.setPos(p.tok(n.Rbrack()))
		p.print(token.RBRACK)
	case vx.KindIndexListExpr:
		n := f.IndexListExpr(x)
		p.expr1(n.X(), token.HighestPrec, 1)
		p.setPos(p.tok(n.Tok()))
		p.print(token.LBRACK)
		p.exprList(p.tok(n.Tok()), n.Indices(), depth+1, commaTerm, p.tok(n.Rbrack()))
		p.setPos(p.tok(n.Rbrack()))
		p.print(token.RBRACK)
	case vx.KindSliceExpr:
		p.sliceExpr(x, depth)
	case vx.KindCallExpr:
		p.callExpr(x, depth)
	case vx.KindCompositeLit:
		n := f.CompositeLit(x)
		if n.Type() != 0 {
			p.expr1(n.Type(), token.HighestPrec, depth)
		}
		p.level++
		lbrace, rbrace := p.tok(n.Tok()), p.tok(n.Rbrace())
		p.setPos(lbrace)
		p.print(token.LBRACE)
		elts := n.Elts()
		p.exprList(lbrace, elts, 1, commaTerm, rbrace)
		mode := noExtraLinebreak
		if len(elts) > 0 {
			mode |= noExtraBlank
		}
		p.print(indent, unindent, mode)
		p.setPos(rbrace)
		p.print(token.RBRACE, mode)
		p.level--
	case vx.KindEllipsis:
		p.print(token.ELLIPSIS)
		if e := f.Ellipsis(x).Elt(); e != 0 {
			p.expr(e)
		}
	case vx.KindArrayType:
		n := f.ArrayType(x)
		p.print(token.LBRACK)
		if n.Len() != 0 {
			p.expr(n.Len())
		}
		p.print(token.RBRACK)
		p.expr(n.Elt())
	case vx.KindStructType:
		p.print(token.STRUCT)
		p.fieldList(f.StructType(x).Fields(), true)
	case vx.KindFuncType:
		p.print(token.FUNC)
		p.signature(x)
	case vx.KindInterfaceType:
		p.print(token.INTERFACE)
		p.fieldList(f.InterfaceType(x).Methods(), false)
	case vx.KindMapType:
		n := f.MapType(x)
		p.print(token.MAP, token.LBRACK)
		p.expr(n.Key())
		p.print(token.RBRACK)
		p.expr(n.Value())
	case vx.KindChanType:
		n := f.ChanType(x)
		switch n.Dir() {
		case chanSend | chanRecv:
			p.print(token.CHAN)
		case chanRecv:
			p.print(token.ARROW, token.CHAN)
		case chanSend:
			p.print(token.CHAN)
			p.setPos(p.tok(n.Arrow()))
			p.print(token.ARROW)
		}
		p.print(blank)
		p.expr(n.Value())
	default:
		panic(errUnsupported)
	}
}

const (
	chanSend = 1 << iota
	chanRecv
)

func (p *printer) sliceExpr(x vx.NodeID, depth int) {
	n := p.f().SliceExpr(x)
	p.expr1(n.X(), token.HighestPrec, 1)
	p.setPos(p.tok(n.Tok()))
	p.print(token.LBRACK)
	indices := [3]vx.NodeID{n.Low(), n.High(), n.Max()}
	count := 2
	if n.Max() != 0 {
		count = 3
	}
	var needsBlanks bool
	if depth <= 1 {
		var indexCount int
		var hasBinaries bool
		for _, i := range indices[:count] {
			if i != 0 {
				indexCount++
				if p.kind(i) == vx.KindBinaryExpr {
					hasBinaries = true
				}
			}
		}
		needsBlanks = indexCount > 1 && hasBinaries
	}
	for i, ix := range indices[:count] {
		if i > 0 {
			if indices[i-1] != 0 && needsBlanks {
				p.print(blank)
			}
			p.print(token.COLON)
			if ix != 0 && needsBlanks {
				p.print(blank)
			}
		}
		if ix != 0 {
			p.expr0(ix, depth+1)
		}
	}
	p.setPos(p.tok(n.Rbrack()))
	p.print(token.RBRACK)
}

func (p *printer) callExpr(x vx.NodeID, depth int) {
	f := p.f()
	n := f.CallExpr(x)
	args := n.Args()
	if len(args) > 1 {
		depth++
	}
	paren := false
	switch fun := n.Fun(); f.Kind[fun] {
	case vx.KindFuncType:
		paren = true
	case vx.KindChanType:
		paren = f.ChanType(fun).Dir() == chanRecv
	}
	if paren {
		p.print(token.LPAREN)
	}
	wasIndented := p.possibleSelectorExpr(n.Fun(), token.HighestPrec, depth)
	if paren {
		p.print(token.RPAREN)
	}
	lparen, rparen := p.tok(n.Tok()), p.tok(n.Rparen())
	p.setPos(lparen)
	p.print(token.LPAREN)
	if e := n.Ellipsis(); e != vx.NoTok {
		ellipsis := p.tok(e)
		p.exprList(lparen, args, depth, 0, ellipsis)
		p.setPos(ellipsis)
		p.print(token.ELLIPSIS)
		if rparen.IsValid() && p.lineFor(ellipsis) < p.lineFor(rparen) {
			p.print(token.COMMA, formfeed)
		}
	} else {
		p.exprList(lparen, args, depth, commaTerm, rparen)
	}
	p.setPos(rparen)
	p.print(token.RPAREN)
	if wasIndented {
		p.print(unindent)
	}
}

func normalizedNumber(kind token.Token, x string) string {
	if kind != token.INT && kind != token.FLOAT && kind != token.IMAG {
		return x
	}
	if len(x) < 2 {
		return x
	}
	switch x[:2] {
	default:
		if i := strings.LastIndexByte(x, 'E'); i >= 0 {
			x = x[:i] + "e" + x[i+1:]
			break
		}
		if x[len(x)-1] == 'i' && !strings.ContainsAny(x, ".e") {
			x = strings.TrimLeft(x, "0_")
			if x == "i" {
				x = "0i"
			}
		}
	case "0X":
		x = "0x" + x[2:]
		if i := strings.LastIndexByte(x, 'P'); i >= 0 {
			x = x[:i] + "p" + x[i+1:]
		}
	case "0x":
		i := strings.LastIndexByte(x, 'P')
		if i == -1 {
			return x
		}
		x = x[:i] + "p" + x[i+1:]
	case "0O":
		x = "0o" + x[2:]
	case "0o":
		return x
	case "0B":
		x = "0b" + x[2:]
	case "0b":
		return x
	}
	return x
}

func (p *printer) possibleSelectorExpr(x vx.NodeID, prec1, depth int) bool {
	if p.kind(x) == vx.KindSelectorExpr {
		return p.selectorExpr(x, depth, true)
	}
	p.expr1(x, prec1, depth)
	return false
}

func (p *printer) selectorExpr(x vx.NodeID, depth int, isMethod bool) bool {
	n := p.f().SelectorExpr(x)
	p.expr1(n.X(), token.HighestPrec, depth)
	p.print(token.PERIOD)
	if line := p.lineFor(p.start(n.Sel())); p.pos.IsValid() && p.pos.Line < line {
		p.print(indent, newline)
		p.setPos(p.start(n.Sel()))
		p.ident(n.Sel())
		if !isMethod {
			p.print(unindent)
		}
		return true
	}
	p.setPos(p.start(n.Sel()))
	p.ident(n.Sel())
	return false
}

func (p *printer) expr0(x vx.NodeID, depth int) { p.expr1(x, token.LowestPrec, depth) }

func (p *printer) expr(x vx.NodeID) { p.expr1(x, token.LowestPrec, 1) }

func (p *printer) stmtList(list []vx.NodeID, nindent int, nextIsRBrace bool) {
	f := p.f()
	if nindent > 0 {
		p.print(indent)
	}
	var line int
	i := 0
	for _, s := range list {
		if f.Kind[s] == vx.KindEmptyStmt {
			continue
		}
		if len(p.output) > 0 {
			p.linebreak(p.lineFor(p.start(s)), 1, ignore, i == 0 || nindent == 0 || p.linesFrom(line) > 0)
		}
		p.recordLine(&line)
		p.stmt(s, nextIsRBrace && i == len(list)-1)
		for t := s; f.Kind[t] == vx.KindLabeledStmt; t = f.LabeledStmt(t).Stmt() {
			line++
		}
		i++
	}
	if nindent > 0 {
		p.print(unindent)
	}
}

func (p *printer) block(b vx.NodeID, nindent int) {
	n := p.f().BlockStmt(b)
	p.setPos(p.tok(n.Tok()))
	p.print(token.LBRACE)
	p.stmtList(n.List(), nindent, true)
	rbrace := p.tok(n.Rbrace())
	p.linebreak(p.lineFor(rbrace), 1, ignore, true)
	p.setPos(rbrace)
	p.print(token.RBRACE)
}

func (p *printer) isTypeName(x vx.NodeID) bool {
	switch p.kind(x) {
	case vx.KindIdent:
		return true
	case vx.KindSelectorExpr:
		return p.isTypeName(p.f().SelectorExpr(x).X())
	}
	return false
}

func (p *printer) stripParens(x vx.NodeID) vx.NodeID {
	f := p.f()
	if f.Kind[x] != vx.KindParenExpr {
		return x
	}
	inner := f.ParenExpr(x).X()
	strip := true
	p.walker.Walk(f, inner, func(n vx.NodeID) bool {
		switch f.Kind[n] {
		case vx.KindParenExpr:
			return false
		case vx.KindCompositeLit:
			if t := f.CompositeLit(n).Type(); t != 0 && p.isTypeName(t) {
				strip = false
			}
			return false
		}
		return true
	}, nil)
	if strip {
		return p.stripParens(inner)
	}
	return x
}

func (p *printer) stripParensAlways(x vx.NodeID) vx.NodeID {
	for p.kind(x) == vx.KindParenExpr {
		x = p.f().ParenExpr(x).X()
	}
	return x
}

func (p *printer) controlClause(isForStmt bool, init, expr, post vx.NodeID) {
	p.print(blank)
	needsBlank := false
	if init == 0 && post == 0 {
		if expr != 0 {
			p.expr(p.stripParens(expr))
			needsBlank = true
		}
	} else {
		if init != 0 {
			p.stmt(init, false)
		}
		p.print(token.SEMICOLON, blank)
		if expr != 0 {
			p.expr(p.stripParens(expr))
			needsBlank = true
		}
		if isForStmt {
			p.print(token.SEMICOLON, blank)
			needsBlank = false
			if post != 0 {
				p.stmt(post, false)
				needsBlank = true
			}
		}
	}
	if needsBlank {
		p.print(blank)
	}
}

func (p *printer) isCompositeLitLike(x vx.NodeID) bool {
	f := p.f()
	x = p.stripParensAlways(x)
	switch f.Kind[x] {
	case vx.KindCompositeLit:
		return true
	case vx.KindUnaryExpr:
		return p.binOp(x) == token.AND && f.Kind[p.stripParensAlways(f.UnaryExpr(x).X())] == vx.KindCompositeLit
	}
	return false
}

func (p *printer) indentList(list []vx.NodeID) bool {
	if len(list) < 2 {
		return false
	}
	b := p.lineFor(p.start(list[0]))
	e := p.lineFor(p.end(list[len(list)-1]))
	if 0 >= b || b >= e {
		return false
	}
	n := 0
	line := b
	for _, x := range list {
		xb := p.lineFor(p.start(x))
		xe := p.lineFor(p.end(x))
		if line < xb {
			return true
		}
		if xb < xe && !p.isCompositeLitLike(x) {
			n++
		}
		line = xe
	}
	return n > 1
}

func (p *printer) stmt(s vx.NodeID, nextIsRBrace bool) {
	if p.failed {
		return
	}
	f := p.f()
	p.setPos(p.start(s))
	switch f.Kind[s] {
	case vx.KindDeclStmt:
		p.decl(f.DeclStmt(s).Decl())
	case vx.KindEmptyStmt:
	case vx.KindLabeledStmt:
		n := f.LabeledStmt(s)
		p.print(unindent)
		p.expr(n.Label())
		p.setPos(p.tok(n.Tok()))
		p.print(token.COLON, indent)
		if inner := n.Stmt(); f.Kind[inner] == vx.KindEmptyStmt {
			if !nextIsRBrace {
				p.print(newline)
				p.setPos(p.start(inner))
				p.print(token.SEMICOLON)
				break
			}
		} else {
			p.linebreak(p.lineFor(p.start(inner)), 1, ignore, true)
		}
		p.stmt(n.Stmt(), nextIsRBrace)
	case vx.KindExprStmt:
		p.expr0(f.ExprStmt(s).X(), 1)
	case vx.KindSendStmt:
		n := f.SendStmt(s)
		p.expr0(n.Chan(), 1)
		p.print(blank)
		p.setPos(p.tok(n.Tok()))
		p.print(token.ARROW, blank)
		p.expr0(n.Value(), 1)
	case vx.KindIncDecStmt:
		n := f.IncDecStmt(s)
		p.expr0(n.X(), 2)
		p.setPos(p.tok(n.Tok()))
		p.print(p.op(n.Tok()))
	case vx.KindAssignStmt:
		n := f.AssignStmt(s)
		depth := 1
		lhs, rhs := n.Lhs(), n.Rhs()
		if len(lhs) > 1 && len(rhs) > 1 {
			depth++
		}
		tokPos := p.tok(n.Tok())
		p.exprList(p.start(s), lhs, depth, 0, tokPos)
		p.print(blank)
		p.setPos(tokPos)
		p.print(p.op(n.Tok()), blank)
		p.exprList(tokPos, rhs, depth, 0, 0)
	case vx.KindGoStmt:
		p.print(token.GO, blank)
		p.expr(f.GoStmt(s).Call())
	case vx.KindDeferStmt:
		p.print(token.DEFER, blank)
		p.expr(f.DeferStmt(s).Call())
	case vx.KindReturnStmt:
		p.print(token.RETURN)
		if results := f.ReturnStmt(s).Results(); len(results) > 0 {
			p.print(blank)
			if p.indentList(results) {
				p.print(indent)
				p.exprList(0, results, 1, noIndent, 0)
				p.print(unindent)
			} else {
				p.exprList(0, results, 1, 0, 0)
			}
		}
	case vx.KindBranchStmt:
		n := f.BranchStmt(s)
		p.print(p.op(n.Tok()))
		if n.Label() != 0 {
			p.print(blank)
			p.expr(n.Label())
		}
	case vx.KindBlockStmt:
		p.block(s, 1)
	case vx.KindIfStmt:
		n := f.IfStmt(s)
		p.print(token.IF)
		p.controlClause(false, n.Init(), n.Cond(), 0)
		p.block(n.Body(), 1)
		if e := n.Else(); e != 0 {
			p.print(blank, token.ELSE, blank)
			switch f.Kind[e] {
			case vx.KindBlockStmt, vx.KindIfStmt:
				p.stmt(e, nextIsRBrace)
			default:
				p.print(token.LBRACE, indent, formfeed)
				p.stmt(e, true)
				p.print(unindent, formfeed, token.RBRACE)
			}
		}
	case vx.KindCaseClause:
		n := f.CaseClause(s)
		if list := n.List(); len(list) > 0 {
			p.print(token.CASE, blank)
			p.exprList(p.start(s), list, 1, 0, p.tok(n.Colon()))
		} else {
			p.print(token.DEFAULT)
		}
		p.setPos(p.tok(n.Colon()))
		p.print(token.COLON)
		p.stmtList(n.Body(), 1, nextIsRBrace)
	case vx.KindSwitchStmt:
		n := f.SwitchStmt(s)
		p.print(token.SWITCH)
		p.controlClause(false, n.Init(), n.Tag(), 0)
		p.block(n.Body(), 0)
	case vx.KindTypeSwitchStmt:
		n := f.TypeSwitchStmt(s)
		p.print(token.SWITCH)
		if n.Init() != 0 {
			p.print(blank)
			p.stmt(n.Init(), false)
			p.print(token.SEMICOLON)
		}
		p.print(blank)
		p.stmt(n.Assign(), false)
		p.print(blank)
		p.block(n.Body(), 0)
	case vx.KindCommClause:
		n := f.CommClause(s)
		if n.Comm() != 0 {
			p.print(token.CASE, blank)
			p.stmt(n.Comm(), false)
		} else {
			p.print(token.DEFAULT)
		}
		p.setPos(p.tok(n.Colon()))
		p.print(token.COLON)
		p.stmtList(n.Body(), 1, nextIsRBrace)
	case vx.KindSelectStmt:
		p.print(token.SELECT, blank)
		body := f.BlockStmt(f.SelectStmt(s).Body())
		rbrace := p.tok(body.Rbrace())
		if len(body.List()) == 0 && !p.commentBefore(p.posFor(rbrace)) {
			p.setPos(p.tok(body.Tok()))
			p.print(token.LBRACE)
			p.setPos(rbrace)
			p.print(token.RBRACE)
		} else {
			p.block(body.ID, 0)
		}
	case vx.KindForStmt:
		n := f.ForStmt(s)
		p.print(token.FOR)
		p.controlClause(true, n.Init(), n.Cond(), n.Post())
		p.block(n.Body(), 1)
	case vx.KindRangeStmt:
		n := f.RangeStmt(s)
		p.print(token.FOR, blank)
		if n.Key() != 0 {
			p.expr(n.Key())
			if v := n.Value(); v != 0 {
				p.setPos(p.start(v))
				p.print(token.COMMA, blank)
				p.expr(v)
			}
			p.print(blank)
			p.setPos(p.tok(n.TokPos()))
			p.print(p.op(n.TokPos()), blank)
		}
		p.print(token.RANGE, blank)
		p.expr(p.stripParens(n.X()))
		p.print(blank)
		p.block(n.Body(), 1)
	default:
		panic(errUnsupported)
	}
}

func (p *printer) keepTypeColumn(specs []vx.NodeID) []bool {
	m := make([]bool, len(specs))
	populate := func(i, j int, keepType bool) {
		if keepType {
			for ; i < j; i++ {
				m[i] = true
			}
		}
	}
	i0 := -1
	var keepType bool
	for i, s := range specs {
		t := p.f().ValueSpec(s)
		if len(t.Values()) > 0 {
			if i0 < 0 {
				i0 = i
				keepType = false
			}
		} else if i0 >= 0 {
			populate(i0, i, keepType)
			i0 = -1
		}
		if t.Type() != 0 {
			keepType = true
		}
	}
	if i0 >= 0 {
		populate(i0, len(specs), keepType)
	}
	return m
}

func (p *printer) valueSpec(s vx.NodeID, keepType bool) {
	n := p.f().ValueSpec(s)
	p.setComment(p.file.group(n.Doc()))
	p.identList(n.Names(), false)
	extraTabs := 3
	if n.Type() != 0 || keepType {
		p.print(vtab)
		extraTabs--
	}
	if n.Type() != 0 {
		p.expr(n.Type())
	}
	if values := n.Values(); len(values) > 0 {
		p.print(vtab, token.ASSIGN, blank)
		p.exprList(0, values, 1, 0, 0)
		extraTabs--
	}
	if n.Comment() != 0 {
		for ; extraTabs > 0; extraTabs-- {
			p.print(vtab)
		}
		p.setComment(p.file.group(n.Comment()))
	}
}

func sanitizedImportPath(value string) (string, bool) {
	s, err := strconv.Unquote(value)
	if err != nil || s == "" {
		return value, true
	}
	const illegalChars = `!"#$%&'()*,:;<=>?[\]^{|}` + "`�"
	for _, r := range s {
		if !unicode.IsGraphic(r) || unicode.IsSpace(r) || strings.ContainsRune(illegalChars, r) {
			return value, true
		}
	}
	q := strconv.Quote(s)
	return q, q == value
}

func (p *printer) spec(s vx.NodeID, n int, doIndent bool) {
	if p.failed {
		return
	}
	f := p.f()
	switch f.Kind[s] {
	case vx.KindImportSpec:
		is := f.ImportSpec(s)
		p.setComment(p.file.group(is.Doc()))
		if is.Name() != 0 {
			p.expr(is.Name())
			p.print(blank)
		}
		path := is.Path()
		p.setPos(p.start(path))
		t := f.Tok[path]
		value, _ := sanitizedImportPath(p.file.commentText(t))
		p.printWord(value, p.op(t), true)
		p.setComment(p.file.group(is.Comment()))
	case vx.KindValueSpec:
		vs := f.ValueSpec(s)
		p.setComment(p.file.group(vs.Doc()))
		p.identList(vs.Names(), doIndent)
		if vs.Type() != 0 {
			p.print(blank)
			p.expr(vs.Type())
		}
		if values := vs.Values(); len(values) > 0 {
			p.print(blank, token.ASSIGN, blank)
			p.exprList(0, values, 1, 0, 0)
		}
		p.setComment(p.file.group(vs.Comment()))
	case vx.KindTypeSpec:
		ts := f.TypeSpec(s)
		p.setComment(p.file.group(ts.Doc()))
		p.expr(ts.Name())
		if ts.TypeParams() != 0 {
			p.parameters(ts.TypeParams(), typeTParam)
		}
		if n == 1 {
			p.print(blank)
		} else {
			p.print(vtab)
		}
		if ts.Assign() != vx.NoTok {
			p.print(token.ASSIGN, blank)
		}
		p.expr(ts.Type())
		p.setComment(p.file.group(ts.Comment()))
	default:
		panic(errUnsupported)
	}
}

func (p *printer) genDecl(d vx.NodeID) {
	n := p.f().GenDecl(d)
	p.setComment(p.file.group(n.Doc()))
	p.setPos(p.start(d))
	tok := p.op(n.Tok())
	p.print(tok, blank)
	specs := n.Specs()
	if n.Lparen() != vx.NoTok || len(specs) != 1 {
		p.setPos(p.tok(n.Lparen()))
		p.print(token.LPAREN)
		if len(specs) > 0 {
			p.print(indent, formfeed)
			var line int
			if len(specs) > 1 && (tok == token.CONST || tok == token.VAR) {
				keepType := p.keepTypeColumn(specs)
				for i, s := range specs {
					if i > 0 {
						p.linebreak(p.lineFor(p.start(s)), 1, ignore, p.linesFrom(line) > 0)
					}
					p.recordLine(&line)
					p.valueSpec(s, keepType[i])
				}
			} else {
				for i, s := range specs {
					if i > 0 {
						p.linebreak(p.lineFor(p.start(s)), 1, ignore, p.linesFrom(line) > 0)
					}
					p.recordLine(&line)
					p.spec(s, len(specs), false)
				}
			}
			p.print(unindent, formfeed)
		}
		p.setPos(p.tok(n.Rparen()))
		p.print(token.RPAREN)
	} else if len(specs) > 0 {
		p.spec(specs[0], 1, true)
	}
}

func (p *printer) nodeSize(n vx.NodeID, maxSize int) int {
	sizes := p.file.sizes
	if s := sizes[n]; s >= 0 {
		return s
	}
	size := maxSize + 1
	sizes[n] = size
	if w, leaf := p.shortcutSize(n, maxSize); leaf {
		if w <= maxSize {
			size = w
			sizes[n] = size
		}
		return size
	}
	sub := p.file.subPrinter()
	defer p.file.release(sub)
	if !sizeOnOneLine(sub, n) {
		return size
	}
	if w := trimmedLen(sub.output); w <= maxSize {
		size = w
		sizes[n] = size
	}
	return size
}

func (p *printer) shortcutSize(n vx.NodeID, maxSize int) (int, bool) {
	if p.kind(n) != vx.KindKeyValueExpr {
		return p.leafSize(n)
	}
	pair := p.f().KeyValueExpr(n)
	k := p.nodeSize(pair.Key(), maxSize)
	if k > maxSize {
		return infinity, true
	}
	v := p.nodeSize(pair.Value(), maxSize)
	if v > maxSize {
		return infinity, true
	}
	return k + len(": ") + v, true
}

func (p *printer) leafSize(n vx.NodeID) (int, bool) {
	switch p.kind(n) {
	case vx.KindIdent:
		return len(p.file.identText(n)), true
	case vx.KindBasicLit:
		t := p.f().Tok[n]
		text := normalizedNumber(p.op(t), p.file.commentText(t))
		if strings.ContainsAny(text, "\n\f") {
			return infinity, true
		}
		return len(text), true
	}
	return 0, false
}

func trimmedLen(out []byte) int {
	n, space, escaped := 0, 0, false
	for _, b := range out {
		switch {
		case b == align.Escape:
			escaped = !escaped
			if escaped {
				n += space
				space = 0
			}
		case escaped:
			n++
		case b == ' ' || b == '\t' || b == '\v':
			space++
		default:
			n += space + 1
			space = 0
		}
	}
	return n
}

func sizeOnOneLine(sub *printer, n vx.NodeID) bool {
	sub.sizing = true
	sub.printNode(n)
	if sub.failed {
		return false
	}
	sub.impliedSemi = false
	sub.flush(position{Offset: infinity, Line: infinity}, token.EOF)
	return !sub.failed
}

func (p *printer) numLines(n vx.NodeID) int {
	if from := p.start(n); from.IsValid() {
		if to := p.end(n); to.IsValid() {
			return p.lineFor(to) - p.lineFor(from) + 1
		}
	}
	return infinity
}

func (p *printer) bodySize(b vx.NodeID, maxSize int) int {
	n := p.f().BlockStmt(b)
	pos1 := p.start(b)
	pos2 := p.tok(n.Rbrace())
	if pos1.IsValid() && pos2.IsValid() && p.lineFor(pos1) != p.lineFor(pos2) {
		return maxSize + 1
	}
	list := n.List()
	if len(list) > 5 {
		return maxSize + 1
	}
	bodySize := p.commentSizeBefore(p.posFor(pos2))
	for i, s := range list {
		if bodySize > maxSize {
			break
		}
		if i > 0 {
			bodySize += 2
		}
		bodySize += p.nodeSize(s, maxSize)
	}
	return bodySize
}

func (p *printer) funcBody(headerSize int, sep whiteSpace, b vx.NodeID) {
	if b == 0 {
		return
	}
	saved := p.level
	defer func() { p.level = saved }()
	p.level = 0
	const maxSize = 100
	n := p.f().BlockStmt(b)
	if headerSize+p.bodySize(b, maxSize) <= maxSize {
		p.print(sep)
		p.setPos(p.tok(n.Tok()))
		p.print(token.LBRACE)
		list := n.List()
		if len(list) > 0 {
			p.print(blank)
			for i, s := range list {
				if i > 0 {
					p.print(token.SEMICOLON, blank)
				}
				p.stmt(s, i == len(list)-1)
			}
			p.print(blank)
		}
		p.print(noExtraLinebreak)
		p.setPos(p.tok(n.Rbrace()))
		p.print(token.RBRACE, noExtraLinebreak)
		return
	}
	if sep != ignore {
		p.print(blank)
	}
	p.block(b, 1)
}

func (p *printer) distanceFrom(startPos pos, startOutCol int) int {
	if startPos.IsValid() && p.pos.IsValid() && p.posFor(startPos).Line == p.pos.Line {
		return p.out.Column - startOutCol
	}
	return infinity
}

func (p *printer) funcDecl(d vx.NodeID) {
	n := p.f().FuncDecl(d)
	p.setComment(p.file.group(n.Doc()))
	p.setPos(p.start(d))
	p.print(token.FUNC, blank)
	startCol := p.out.Column - len("func ")
	if n.Recv() != 0 {
		p.parameters(n.Recv(), funcParam)
		p.print(blank)
	}
	p.expr(n.Name())
	p.signature(n.Type())
	p.funcBody(p.distanceFrom(p.start(d), startCol), vtab, n.Body())
}

func (p *printer) decl(d vx.NodeID) {
	if p.failed {
		return
	}
	switch p.kind(d) {
	case vx.KindGenDecl:
		p.genDecl(d)
	case vx.KindFuncDecl:
		p.funcDecl(d)
	default:
		panic(errUnsupported)
	}
}

func (p *printer) declToken(d vx.NodeID) token.Token {
	switch p.kind(d) {
	case vx.KindGenDecl:
		return p.op(p.f().Tok[d])
	case vx.KindFuncDecl:
		return token.FUNC
	}
	return token.ILLEGAL
}

func (p *printer) docOf(d vx.NodeID) uint32 {
	switch p.kind(d) {
	case vx.KindGenDecl:
		return p.f().GenDecl(d).Doc()
	case vx.KindFuncDecl:
		return p.f().FuncDecl(d).Doc()
	}
	return 0
}

func (p *printer) declList(list []vx.NodeID) {
	tok := token.ILLEGAL
	for _, d := range list {
		prev := tok
		tok = p.declToken(d)
		if len(p.output) > 0 {
			least := 1
			if prev != tok || p.docOf(d) != 0 {
				least = 2
			}
			p.linebreak(p.lineFor(p.start(d)), least, ignore, tok == token.FUNC && p.numLines(d) > 1)
		}
		p.decl(d)
	}
}

func (p *printer) fileNode(id vx.NodeID) {
	r := p.f().Root(id)
	p.setComment(p.file.group(r.Doc()))
	p.setPos(p.tok(r.Tok()))
	p.print(token.PACKAGE, blank)
	p.expr(r.Name())
	p.declList(r.Decls())
	p.print(newline)
}
