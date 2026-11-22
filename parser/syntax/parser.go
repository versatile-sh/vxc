// Package syntax is vxc_parser: it parses a Go file over package scan's tokens into package ast's node store, with
// function bodies matched by their braces and kept lazy; its decisions follow go/parser (see NOTICE).
package syntax

import (
	"bytes"
	"errors"
	"fmt"
	"go/build/constraint"
	"go/token"
	"sort"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

// Error is a syntax error: the byte offset it is reported at and a message.
type Error struct {
	Offset int
	Msg    string
}

// Error formats the offset and the message.
func (e *Error) Error() string { return fmt.Sprintf("offset %d: %s", e.Offset, e.Msg) }

// ErrLexical reports a file with lexical errors, which the parser rejects before parsing.
var ErrLexical = errors.New("syntax: lexical error")

type run struct {
	next       uint32
	lead, line uint32
}

type param struct{ name, typ ast.NodeID }

// Parser parses one file at a time into buffers it reuses; it is not safe for concurrent use.
type Parser struct {
	sc      scan.Scanner
	f       ast.File
	runs    []run
	opens   []uint32
	stack   []ast.NodeID
	params  []param
	kinds   []scan.Kind
	i       uint32
	tok     scan.Kind
	lead    uint32
	line    uint32
	run     int
	exprLev int
	inRHS   bool
}

// Parse parses src and returns its node store, valid until the next Parse. Function bodies are not parsed: each is a
// BlockStmt holding only its braces.
func (p *Parser) Parse(src []byte) (f *ast.File, err error) {
	if err := p.sc.Scan(src); err != nil {
		return nil, err
	}
	if errs := p.sc.Errors(); len(errs) > 0 {
		return nil, &Error{Offset: errs[0].Offset, Msg: errs[0].Msg}
	}
	p.f.Reset(src)
	p.f.TokKind, p.f.TokOff, p.f.TokEnd = p.sc.Kinds(), p.sc.Offsets(), p.sc.Ends()
	p.f.LineDirs = p.sc.LineDirectives()
	p.kinds = p.f.TokKind
	p.lines()
	if err := p.prepare(); err != nil {
		return nil, err
	}
	p.f.ResetNames(len(p.kinds))
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			f, err = nil, e
		}
	}()
	p.parseFile()
	p.f.SetParents()
	return &p.f, nil
}

func (p *Parser) lines() {
	src := p.f.Src
	p.f.Lines = append(p.f.Lines[:0], 0)
	for off := 0; ; {
		i := bytes.IndexByte(src[off:], '\n')
		if i < 0 {
			break
		}
		off += i + 1
		if off >= len(src) {
			break
		}
		p.f.Lines = append(p.f.Lines, uint32(off))
	}
}

func (p *Parser) lineFor(off uint32) int {
	l := p.f.Lines
	return sort.Search(len(l), func(i int) bool { return l[i] > off })
}

func (p *Parser) prepare() error {
	f := p.f
	n := len(p.kinds)
	if cap(p.f.Match) < n {
		p.f.Match = make([]uint32, n)
	}
	p.f.Match = p.f.Match[:n]
	match := p.f.Match
	p.opens = p.opens[:0]
	p.runs = p.runs[:0]
	comments := f.Comments[:0]
	runStart := -1
	for i, k := range p.kinds {
		switch k {
		case scan.Comment:
			comments = append(comments, uint32(i))
			if runStart < 0 {
				runStart = i
			}
			continue
		case scan.Lparen, scan.Lbrack, scan.Lbrace:
			p.opens = append(p.opens, uint32(i))
		case scan.Rparen, scan.Rbrack, scan.Rbrace:
			if len(p.opens) == 0 {
				return &Error{Offset: int(f.TokOff[i]), Msg: "unbalanced " + k.Token().String()}
			}
			o := p.opens[len(p.opens)-1]
			if p.kinds[o]+(scan.Rparen-scan.Lparen) != k {
				return &Error{Offset: int(f.TokOff[i]), Msg: "mismatched " + k.Token().String()}
			}
			p.opens = p.opens[:len(p.opens)-1]
			match[o], match[i] = uint32(i), o
		}
		if runStart >= 0 {
			p.runs = append(p.runs, run{next: uint32(i)})
			runStart = -1
		}
	}
	if len(p.opens) > 0 {
		o := p.opens[len(p.opens)-1]
		return &Error{Offset: int(f.TokOff[o]), Msg: "unclosed " + p.kinds[o].Token().String()}
	}
	p.f.Comments = comments
	p.groupComments()
	return nil
}

func (p *Parser) groupComments() {
	f := &p.f
	ci := 0
	for r := range p.runs {
		next := p.runs[r].next
		first := next
		for first > 0 && p.kinds[first-1] == scan.Comment {
			first--
		}
		i := first
		lineOfTok := func(t uint32) int { return p.lineFor(f.TokOff[t]) }
		consume := func(n int) (uint32, int) {
			start := ci
			endline := lineOfTok(i)
			for i < next && lineOfTok(i) <= endline+n {
				endline = p.lineFor(f.TokEnd[i] - 1)
				i++
				ci++
			}
			f.Groups = append(f.Groups, ast.Group{Start: uint32(start), End: uint32(ci)})
			return uint32(len(f.Groups)), endline
		}
		var lead, line, g uint32
		if first > 0 && lineOfTok(i) == lineOfTok(first-1) {
			var endline int
			g, endline = consume(0)
			if lineOfTok(i) != endline || p.kinds[i] == scan.Semicolon || p.kinds[i] == scan.AutoSemi || p.kinds[i] == scan.EOF {
				line = g
			}
		}
		endline := -1
		for i < next {
			g, endline = consume(1)
		}
		if endline+1 == lineOfTok(i) {
			lead = g
		}
		if first == 0 {
			p.goVersion(0, next)
		}
		p.runs[r].lead, p.runs[r].line = lead, line
	}
}

func (p *Parser) goVersion(from, to uint32) {
	for t := from; t < to; t++ {
		text := p.f.TokText(t)
		if text[1] == '/' && bytes.IndexByte(text, '\r') >= 0 {
			text = bytes.ReplaceAll(text, []byte("\r"), nil)
		}
		if !bytes.HasPrefix(text, []byte("//go:build")) {
			continue
		}
		if x, err := constraint.Parse(string(text)); err == nil {
			p.f.GoVersion = constraint.GoVersion(x)
		}
	}
}

func (p *Parser) fail(t uint32, msg string) {
	panic(&Error{Offset: int(p.f.TokOff[t]), Msg: msg})
}

func (p *Parser) errorExpected(what string) {
	found := "'" + p.tok.Token().String() + "'"
	switch {
	case p.tok == scan.AutoSemi:
		found = "newline"
	case p.tok.Token().IsLiteral():
		found = string(p.f.TokText(p.i))
	}
	p.fail(p.i, "expected "+what+", found "+found)
}

func (p *Parser) next() {
	p.lead, p.line = 0, 0
	p.i++
	if p.kinds[p.i] == scan.Comment {
		r := p.runs[p.run]
		p.run++
		p.lead, p.line = r.lead, r.line
		p.i = r.next
	}
	p.tok = p.kinds[p.i]
}

func (p *Parser) start() {
	p.run = 0
	p.lead, p.line = 0, 0
	p.i = 0
	if p.kinds[0] == scan.Comment {
		r := p.runs[0]
		p.run = 1
		p.lead = r.lead
		p.i = r.next
	}
	p.tok = p.kinds[p.i]
	p.exprLev, p.inRHS = 0, false
	p.stack, p.params = p.stack[:0], p.params[:0]
}

func (p *Parser) expect(k scan.Kind) uint32 {
	t := p.i
	if p.tok != k {
		p.errorExpected("'" + k.Token().String() + "'")
	}
	p.next()
	return t
}

func (p *Parser) semi() bool { return p.tok == scan.Semicolon || p.tok == scan.AutoSemi }

func (p *Parser) expectClosing(k scan.Kind, context string) uint32 {
	if p.tok != k && p.tok == scan.AutoSemi {
		p.fail(p.i, "missing ',' before newline in "+context)
	}
	return p.expect(k)
}

func (p *Parser) expectSemi() uint32 {
	switch p.tok {
	case scan.Rparen, scan.Rbrace:
		return 0
	case scan.Semicolon:
		p.next()
		return p.line
	case scan.AutoSemi:
		c := p.line
		p.next()
		return c
	}
	p.errorExpected("';'")
	return 0
}

func (p *Parser) atComma(context string, follow scan.Kind) bool {
	if p.tok == scan.Comma {
		return true
	}
	if p.tok != follow {
		p.fail(p.i, "missing ',' in "+context)
	}
	return false
}

func (p *Parser) mark() int { return len(p.stack) }

func (p *Parser) push(id ast.NodeID) { p.stack = append(p.stack, id) }

func (p *Parser) list(mark int) uint32 {
	at := p.f.NewList(p.stack[mark:])
	p.stack = p.stack[:mark]
	return at
}

func (p *Parser) parseFile() {
	p.start()
	root := p.f.NewRoot(ast.NoTok, 0, 0, 0)
	r := p.f.Root(root)
	doc := p.lead
	pkg := p.expect(scan.Package)
	name := p.parseIdent()
	p.expectSemi()
	m := p.mark()
	for p.tok == scan.Import {
		p.push(p.parseGenDecl(scan.Import))
	}
	prev := scan.Import
	for p.tok != scan.EOF {
		if p.tok == scan.Import && prev != scan.Import {
			p.fail(p.i, "imports must appear before other declarations")
		}
		prev = p.tok
		p.push(p.parseDecl())
	}
	p.f.Tok[root] = pkg
	r.SetDoc(doc)
	r.SetName(name)
	r.SetDecls(p.list(m))
}

func (p *Parser) parseDecl() ast.NodeID {
	switch p.tok {
	case scan.Import, scan.Const, scan.Var, scan.Type:
		return p.parseGenDecl(p.tok)
	case scan.Func:
		return p.parseFuncDecl()
	}
	p.errorExpected("declaration")
	return 0
}

func (p *Parser) parseGenDecl(keyword scan.Kind) ast.NodeID {
	doc := p.lead
	pos := p.expect(keyword)
	lparen := ast.NoTok
	m := p.mark()
	if p.tok == scan.Lparen {
		lparen = p.i
		p.next()
		for p.tok != scan.Rparen && p.tok != scan.EOF {
			p.push(p.parseSpec(p.lead, keyword))
		}
		p.expect(scan.Rparen)
		p.expectSemi()
	} else {
		p.push(p.parseSpec(0, keyword))
	}
	return p.f.NewGenDecl(pos, doc, lparen, p.list(m))
}

func (p *Parser) parseSpec(doc uint32, keyword scan.Kind) ast.NodeID {
	switch keyword {
	case scan.Import:
		return p.parseImportSpec(doc)
	case scan.Type:
		return p.parseTypeSpec(doc)
	}
	return p.parseValueSpec(doc, keyword)
}

func (p *Parser) parseImportSpec(doc uint32) ast.NodeID {
	var name ast.NodeID
	switch p.tok {
	case scan.Ident:
		name = p.parseIdent()
	case scan.Period:
		name = p.f.NewIdent(p.i, p.f.Intern(p.i))
		p.next()
	}
	if p.tok != scan.String {
		p.fail(p.i, "missing import path")
	}
	path := p.f.NewBasicLit(p.i)
	p.next()
	comment := p.expectSemi()
	id := p.f.NewImportSpec(ast.NoTok, doc, name, path, comment)
	p.f.Imports = append(p.f.Imports, id)
	return id
}

func (p *Parser) parseValueSpec(doc uint32, keyword scan.Kind) ast.NodeID {
	names := p.parseIdentList()
	var typ ast.NodeID
	var values uint32
	if keyword == scan.Const {
		if p.tok != scan.EOF && !p.semi() && p.tok != scan.Rparen {
			typ = p.tryIdentOrType()
			if p.tok == scan.Assign {
				p.next()
				values = p.parseList(true)
			}
		}
	} else {
		if p.tok != scan.Assign {
			typ = p.parseType()
		}
		if p.tok == scan.Assign {
			p.next()
			values = p.parseList(true)
		}
	}
	comment := p.expectSemi()
	return p.f.NewValueSpec(ast.NoTok, doc, names, typ, values, comment)
}

func (p *Parser) parseTypeSpec(doc uint32) ast.NodeID {
	name := p.parseIdent()
	spec := p.f.NewTypeSpec(ast.NoTok, doc, name, 0, ast.NoTok, 0, 0)
	s := p.f.TypeSpec(spec)
	if p.tok == scan.Lbrack {
		lbrack := p.i
		p.next()
		if p.tok == scan.Ident {
			x := p.parseIdent()
			if p.tok != scan.Lbrack {
				p.exprLev++
				lhs := p.parsePrimaryExpr(x)
				x = p.parseBinaryExpr(lhs, token.LowestPrec+1)
				p.exprLev--
			}
			if pname, ptype := p.extractName(x, p.tok == scan.Comma); pname != 0 && (ptype != 0 || p.tok != scan.Rbrack) {
				list := p.parseParameterList(pname, ptype, scan.Rbrack, false)
				p.expect(scan.Rbrack)
				s.SetTypeParams(p.f.NewFieldList(lbrack, list))
				if p.tok == scan.Assign {
					s.SetAssign(p.i)
					p.next()
				}
				s.SetType(p.parseType())
			} else {
				s.SetType(p.parseArrayType(lbrack, x))
			}
		} else {
			s.SetType(p.parseArrayType(lbrack, 0))
		}
	} else {
		if p.tok == scan.Assign {
			s.SetAssign(p.i)
			p.next()
		}
		s.SetType(p.parseType())
	}
	s.SetComment(p.expectSemi())
	return spec
}

func (p *Parser) extractName(x ast.NodeID, force bool) (ast.NodeID, ast.NodeID) {
	f := &p.f
	switch f.Kind[x] {
	case ast.KindIdent:
		return x, 0
	case ast.KindBinaryExpr:
		b := f.BinaryExpr(x)
		switch f.TokKind[b.Tok()] {
		case scan.Mul:
			if f.Kind[b.X()] == ast.KindIdent && (force || p.isTypeElem(b.Y())) {
				f.Kind[x] = ast.KindNone
				return b.X(), f.NewStarExpr(b.Tok(), b.Y())
			}
		case scan.Or:
			if name, lhs := p.extractName(b.X(), force || p.isTypeElem(b.Y())); name != 0 && lhs != 0 {
				f.Kind[x] = ast.KindNone
				return name, f.NewBinaryExpr(b.Tok(), lhs, b.Y())
			}
		}
	case ast.KindCallExpr:
		c := f.CallExpr(x)
		if f.Kind[c.Fun()] == ast.KindIdent {
			args := c.Args()
			if len(args) == 1 && c.Ellipsis() == ast.NoTok && (force || p.isTypeElem(args[0])) {
				f.Kind[x] = ast.KindNone
				return c.Fun(), f.NewParenExpr(c.Tok(), args[0])
			}
		}
	}
	return 0, x
}

func (p *Parser) isTypeElem(x ast.NodeID) bool {
	f := &p.f
	switch f.Kind[x] {
	case ast.KindArrayType, ast.KindStructType, ast.KindFuncType, ast.KindInterfaceType, ast.KindMapType, ast.KindChanType:
		return true
	case ast.KindBinaryExpr:
		b := f.BinaryExpr(x)
		return p.isTypeElem(b.X()) || p.isTypeElem(b.Y())
	case ast.KindUnaryExpr:
		return f.TokKind[f.Tok[x]] == scan.Tilde
	case ast.KindParenExpr:
		return p.isTypeElem(f.ParenExpr(x).X())
	}
	return false
}

func (p *Parser) parseFuncDecl() ast.NodeID {
	doc := p.lead
	pos := p.expect(scan.Func)
	var recv ast.NodeID
	if p.tok == scan.Lparen {
		recv = p.parseParameters(false)
	}
	name := p.parseIdent()
	var tparams ast.NodeID
	if p.tok == scan.Lbrack {
		tparams = p.parseTypeParameters()
	}
	params := p.parseParameters(false)
	results := p.parseParameters(true)
	var body ast.NodeID
	switch {
	case p.tok == scan.Lbrace:
		body = p.parseBody()
		p.expectSemi()
	case p.semi():
		p.next()
		if p.tok == scan.Lbrace {
			p.fail(p.i, "unexpected semicolon or newline before {")
		}
	default:
		p.expectSemi()
	}
	typ := p.f.NewFuncType(pos, tparams, params, results)
	return p.f.NewFuncDecl(pos, doc, recv, name, typ, body)
}

func (p *Parser) parseBody() ast.NodeID {
	open := p.i
	if p.tok != scan.Lbrace {
		p.errorExpected("'{'")
	}
	closing := p.f.Match[open]
	for p.run < len(p.runs) && p.runs[p.run].next <= closing {
		p.run++
	}
	p.i, p.tok = closing, scan.Rbrace
	p.next()
	return p.f.NewBlockStmt(open)
}

func (p *Parser) parseIdent() ast.NodeID {
	if p.tok != scan.Ident {
		p.errorExpected("'IDENT'")
	}
	id := p.f.NewIdent(p.i, p.f.Intern(p.i))
	p.next()
	return id
}

func (p *Parser) parseIdentList() uint32 {
	m := p.mark()
	p.push(p.parseIdent())
	for p.tok == scan.Comma {
		p.next()
		p.push(p.parseIdent())
	}
	return p.list(m)
}

func (p *Parser) parseList(inRHS bool) uint32 {
	old := p.inRHS
	p.inRHS = inRHS
	m := p.mark()
	p.push(p.parseExpr())
	for p.tok == scan.Comma {
		p.next()
		p.push(p.parseExpr())
	}
	p.inRHS = old
	return p.list(m)
}

func (p *Parser) parseType() ast.NodeID {
	typ := p.tryIdentOrType()
	if typ == 0 {
		p.errorExpected("type")
	}
	return typ
}

func (p *Parser) parseQualifiedIdent(ident ast.NodeID) ast.NodeID {
	typ := p.parseTypeName(ident)
	if p.tok == scan.Lbrack {
		typ = p.parseTypeInstance(typ)
	}
	return typ
}

func (p *Parser) parseTypeName(ident ast.NodeID) ast.NodeID {
	if ident == 0 {
		ident = p.parseIdent()
	}
	if p.tok == scan.Period {
		dot := p.i
		p.next()
		sel := p.parseIdent()
		return p.f.NewSelectorExpr(dot, ident, sel)
	}
	return ident
}

func (p *Parser) parseArrayType(lbrack uint32, length ast.NodeID) ast.NodeID {
	if length == 0 {
		p.exprLev++
		if p.tok == scan.Ellipsis {
			length = p.f.NewEllipsis(p.i, 0)
			p.next()
		} else if p.tok != scan.Rbrack {
			length = p.parseRHS()
		}
		p.exprLev--
	}
	if p.tok == scan.Comma {
		p.fail(p.i, "unexpected comma; expecting ]")
	}
	p.expect(scan.Rbrack)
	elt := p.parseType()
	return p.f.NewArrayType(lbrack, length, elt)
}

func (p *Parser) parseArrayFieldOrTypeInstance(x ast.NodeID) (ast.NodeID, ast.NodeID) {
	lbrack := p.expect(scan.Lbrack)
	trailingComma := ast.NoTok
	m := p.mark()
	if p.tok != scan.Rbrack {
		p.exprLev++
		p.push(p.parseRHS())
		for p.tok == scan.Comma {
			comma := p.i
			p.next()
			if p.tok == scan.Rbrack {
				trailingComma = comma
				break
			}
			p.push(p.parseRHS())
		}
		p.exprLev--
	}
	p.expect(scan.Rbrack)
	args := p.stack[m:]
	if len(args) == 0 {
		p.stack = p.stack[:m]
		elt := p.parseType()
		return x, p.f.NewArrayType(lbrack, 0, elt)
	}
	if len(args) == 1 {
		elt := p.tryIdentOrType()
		if elt != 0 {
			if trailingComma != ast.NoTok {
				p.fail(trailingComma, "unexpected comma; expecting ]")
			}
			length := args[0]
			p.stack = p.stack[:m]
			return x, p.f.NewArrayType(lbrack, length, elt)
		}
	}
	return 0, p.packIndexExpr(x, lbrack, m)
}

func (p *Parser) packIndexExpr(x ast.NodeID, lbrack uint32, m int) ast.NodeID {
	if len(p.stack)-m == 1 {
		index := p.stack[m]
		p.stack = p.stack[:m]
		return p.f.NewIndexExpr(lbrack, x, index)
	}
	return p.f.NewIndexListExpr(lbrack, x, p.list(m))
}

func (p *Parser) parseFieldDecl() ast.NodeID {
	doc := p.lead
	m := p.mark()
	var typ ast.NodeID
	switch p.tok {
	case scan.Ident:
		name := p.parseIdent()
		if p.tok == scan.Period || p.tok == scan.String || p.semi() || p.tok == scan.Rbrace {
			typ = name
			if p.tok == scan.Period {
				typ = p.parseQualifiedIdent(name)
			}
		} else {
			p.push(name)
			for p.tok == scan.Comma {
				p.next()
				p.push(p.parseIdent())
			}
			if len(p.stack)-m == 1 && p.tok == scan.Lbrack {
				var n ast.NodeID
				n, typ = p.parseArrayFieldOrTypeInstance(name)
				if n == 0 {
					p.stack = p.stack[:m]
				}
			} else {
				typ = p.parseType()
			}
		}
	case scan.Mul:
		star := p.i
		p.next()
		if p.tok == scan.Lparen {
			p.fail(p.i, "cannot parenthesize embedded type")
		}
		typ = p.f.NewStarExpr(star, p.parseQualifiedIdent(0))
	case scan.Lparen:
		p.fail(p.i, "cannot parenthesize embedded type")
	default:
		p.errorExpected("field name or embedded type")
	}
	names := p.list(m)
	var tag ast.NodeID
	if p.tok == scan.String {
		tag = p.f.NewBasicLit(p.i)
		p.next()
	}
	comment := p.expectSemi()
	return p.f.NewField(ast.NoTok, doc, names, typ, tag, comment)
}

func (p *Parser) parseStructType() ast.NodeID {
	pos := p.expect(scan.Struct)
	lbrace := p.expect(scan.Lbrace)
	m := p.mark()
	for p.tok == scan.Ident || p.tok == scan.Mul || p.tok == scan.Lparen {
		p.push(p.parseFieldDecl())
	}
	p.expect(scan.Rbrace)
	return p.f.NewStructType(pos, p.f.NewFieldList(lbrace, p.list(m)))
}

func (p *Parser) parsePointerType() ast.NodeID {
	star := p.expect(scan.Mul)
	return p.f.NewStarExpr(star, p.parseType())
}

func (p *Parser) parseDotsType() ast.NodeID {
	pos := p.expect(scan.Ellipsis)
	return p.f.NewEllipsis(pos, p.parseType())
}

func (p *Parser) parseParamDecl(name ast.NodeID, typeSetsOK bool) (f param) {
	tok := p.tok
	if name != 0 {
		tok = scan.Ident
	} else if typeSetsOK && p.tok == scan.Tilde {
		return param{0, p.embeddedElem(0)}
	}
	switch tok {
	case scan.Ident:
		if name != 0 {
			f.name = name
		} else {
			f.name = p.parseIdent()
		}
		switch p.tok {
		case scan.Ident, scan.Mul, scan.Arrow, scan.Func, scan.Chan, scan.Map, scan.Struct, scan.Interface, scan.Lparen:
			f.typ = p.parseType()
		case scan.Lbrack:
			f.name, f.typ = p.parseArrayFieldOrTypeInstance(f.name)
		case scan.Ellipsis:
			f.typ = p.parseDotsType()
			return
		case scan.Period:
			f.typ = p.parseQualifiedIdent(f.name)
			f.name = 0
		case scan.Tilde:
			if typeSetsOK {
				f.typ = p.embeddedElem(0)
				return
			}
		case scan.Or:
			if typeSetsOK {
				f.typ = p.embeddedElem(f.name)
				f.name = 0
				return
			}
		}
	case scan.Mul, scan.Arrow, scan.Func, scan.Lbrack, scan.Chan, scan.Map, scan.Struct, scan.Interface, scan.Lparen:
		f.typ = p.parseType()
	case scan.Ellipsis:
		f.typ = p.parseDotsType()
		return
	default:
		p.errorExpected("')'")
	}
	if typeSetsOK && p.tok == scan.Or && f.typ != 0 {
		f.typ = p.embeddedElem(f.typ)
	}
	return
}

func (p *Parser) parseParameterList(name0, typ0 ast.NodeID, closing scan.Kind, dddok bool) uint32 {
	tparams := closing == scan.Rbrack
	pm := len(p.params)
	named, typed := 0, 0
	for name0 != 0 || p.tok != closing && p.tok != scan.EOF {
		var par param
		if typ0 != 0 {
			if tparams {
				typ0 = p.embeddedElem(typ0)
			}
			par = param{name0, typ0}
		} else {
			par = p.parseParamDecl(name0, tparams)
		}
		name0, typ0 = 0, 0
		if par.name != 0 || par.typ != 0 {
			p.params = append(p.params, par)
			if par.name != 0 && par.typ != 0 {
				named++
			}
			if par.typ != 0 {
				typed++
			}
		}
		if !p.atComma("parameter list", closing) {
			break
		}
		p.next()
	}
	list := p.params[pm:]
	defer func() { p.params = p.params[:pm] }()
	if len(list) == 0 {
		return 0
	}
	if named == 0 {
		for i := range list {
			if list[i].name != 0 {
				list[i].typ, list[i].name = list[i].name, 0
			}
		}
		if tparams {
			if named == typed {
				p.fail(p.i, "missing type constraint")
			}
			p.fail(p.i, "missing type parameter name")
		}
	} else if named != len(list) {
		var typ ast.NodeID
		for i := range list {
			par := &list[len(list)-i-1]
			switch {
			case par.typ != 0:
				typ = par.typ
				if par.name == 0 {
					p.fail(p.f.Tok[typ], "missing parameter name")
				}
			case typ != 0:
				par.typ = typ
			default:
				p.fail(p.f.Tok[par.name], "missing parameter type")
			}
		}
	}
	for i, par := range list {
		if p.f.Kind[par.typ] == ast.KindEllipsis && (!dddok || i+1 < len(list)) {
			p.fail(p.f.Tok[par.typ], "can only use ... with final parameter")
		}
	}
	m := p.mark()
	if named == 0 {
		for _, par := range list {
			p.push(p.f.NewField(ast.NoTok, 0, 0, par.typ, 0, 0))
		}
		return p.list(m)
	}
	var typ ast.NodeID
	nm := -1
	flush := func() {
		names := p.list(nm)
		p.push(p.f.NewField(ast.NoTok, 0, names, typ, 0, 0))
	}
	for _, par := range list {
		if par.typ != typ {
			if nm >= 0 {
				flush()
			}
			typ = par.typ
			nm = p.mark()
		}
		p.push(par.name)
	}
	flush()
	return p.list(m)
}

func (p *Parser) parseTypeParameters() ast.NodeID {
	lbrack := p.expect(scan.Lbrack)
	var list uint32
	if p.tok != scan.Rbrack {
		list = p.parseParameterList(0, 0, scan.Rbrack, false)
	}
	rbrack := p.expect(scan.Rbrack)
	if list == 0 {
		p.fail(rbrack, "empty type parameter list")
	}
	return p.f.NewFieldList(lbrack, list)
}

func (p *Parser) parseParameters(result bool) ast.NodeID {
	if !result || p.tok == scan.Lparen {
		lparen := p.expect(scan.Lparen)
		var list uint32
		if p.tok != scan.Rparen {
			list = p.parseParameterList(0, 0, scan.Rparen, !result)
		}
		p.expect(scan.Rparen)
		return p.f.NewFieldList(lparen, list)
	}
	if typ := p.tryIdentOrType(); typ != 0 {
		m := p.mark()
		p.push(p.f.NewField(ast.NoTok, 0, 0, typ, 0, 0))
		return p.f.NewFieldList(ast.NoTok, p.list(m))
	}
	return 0
}

func (p *Parser) parseFuncType() ast.NodeID {
	pos := p.expect(scan.Func)
	if p.tok == scan.Lbrack {
		p.fail(p.i, "function type must have no type parameters")
	}
	params := p.parseParameters(false)
	results := p.parseParameters(true)
	return p.f.NewFuncType(pos, 0, params, results)
}

func (p *Parser) parseMethodSpec() ast.NodeID {
	doc := p.lead
	m := p.mark()
	var typ ast.NodeID
	x := p.parseTypeName(0)
	if p.f.Kind[x] == ast.KindIdent {
		switch p.tok {
		case scan.Lbrack:
			lbrack := p.i
			p.next()
			p.exprLev++
			x0 := p.parseExpr()
			p.exprLev--
			if p.f.Kind[x0] == ast.KindIdent && p.tok != scan.Comma && p.tok != scan.Rbrack {
				p.fail(lbrack, "interface method must have no type parameters")
			}
			lm := p.mark()
			p.push(x0)
			if p.atComma("type argument list", scan.Rbrack) {
				p.exprLev++
				p.next()
				for p.tok != scan.Rbrack && p.tok != scan.EOF {
					p.push(p.parseType())
					if !p.atComma("type argument list", scan.Rbrack) {
						break
					}
					p.next()
				}
				p.exprLev--
			}
			p.expectClosing(scan.Rbrack, "type argument list")
			typ = p.packIndexExpr(x, lbrack, lm)
		case scan.Lparen:
			params := p.parseParameters(false)
			results := p.parseParameters(true)
			p.push(x)
			typ = p.f.NewFuncType(ast.NoTok, 0, params, results)
		default:
			typ = x
		}
	} else {
		typ = x
		if p.tok == scan.Lbrack {
			typ = p.parseTypeInstance(typ)
		}
	}
	return p.f.NewField(ast.NoTok, doc, p.list(m), typ, 0, 0)
}

func (p *Parser) embeddedElem(x ast.NodeID) ast.NodeID {
	if x == 0 {
		x = p.embeddedTerm()
	}
	for p.tok == scan.Or {
		op := p.i
		p.next()
		x = p.f.NewBinaryExpr(op, x, p.embeddedTerm())
	}
	return x
}

func (p *Parser) embeddedTerm() ast.NodeID {
	if p.tok == scan.Tilde {
		op := p.i
		p.next()
		return p.f.NewUnaryExpr(op, p.parseType())
	}
	t := p.tryIdentOrType()
	if t == 0 {
		p.errorExpected("~ term or type")
	}
	return t
}

func (p *Parser) parseInterfaceType() ast.NodeID {
	pos := p.expect(scan.Interface)
	lbrace := p.expect(scan.Lbrace)
	m := p.mark()
loop:
	for {
		switch {
		case p.tok == scan.Ident:
			fl := p.parseMethodSpec()
			fd := p.f.Field(fl)
			if len(fd.Names()) == 0 {
				fd.SetType(p.embeddedElem(fd.Type()))
			}
			fd.SetComment(p.expectSemi())
			p.push(fl)
		case p.tok == scan.Tilde:
			typ := p.embeddedElem(0)
			comment := p.expectSemi()
			p.push(p.f.NewField(ast.NoTok, 0, 0, typ, 0, comment))
		default:
			t := p.tryIdentOrType()
			if t == 0 {
				break loop
			}
			typ := p.embeddedElem(t)
			comment := p.expectSemi()
			p.push(p.f.NewField(ast.NoTok, 0, 0, typ, 0, comment))
		}
	}
	p.expect(scan.Rbrace)
	return p.f.NewInterfaceType(pos, p.f.NewFieldList(lbrace, p.list(m)))
}

func (p *Parser) parseMapType() ast.NodeID {
	pos := p.expect(scan.Map)
	p.expect(scan.Lbrack)
	key := p.parseType()
	p.expect(scan.Rbrack)
	return p.f.NewMapType(pos, key, p.parseType())
}

func (p *Parser) parseChanType() ast.NodeID {
	pos := p.i
	dir := uint32(goSend | goRecv)
	arrow := ast.NoTok
	if p.tok == scan.Chan {
		p.next()
		if p.tok == scan.Arrow {
			arrow = p.i
			p.next()
			dir = goSend
		}
	} else {
		arrow = p.expect(scan.Arrow)
		p.expect(scan.Chan)
		dir = goRecv
	}
	value := p.parseType()
	return p.f.NewChanType(pos, value, arrow, dir)
}

const (
	goSend = 1 << iota
	goRecv
)

func (p *Parser) parseTypeInstance(typ ast.NodeID) ast.NodeID {
	opening := p.expect(scan.Lbrack)
	p.exprLev++
	m := p.mark()
	for p.tok != scan.Rbrack && p.tok != scan.EOF {
		p.push(p.parseType())
		if !p.atComma("type argument list", scan.Rbrack) {
			break
		}
		p.next()
	}
	p.exprLev--
	closing := p.expectClosing(scan.Rbrack, "type argument list")
	if len(p.stack) == m {
		p.fail(closing, "expected type argument list")
	}
	return p.packIndexExpr(typ, opening, m)
}

func (p *Parser) tryIdentOrType() ast.NodeID {
	switch p.tok {
	case scan.Ident:
		typ := p.parseTypeName(0)
		if p.tok == scan.Lbrack {
			typ = p.parseTypeInstance(typ)
		}
		return typ
	case scan.Lbrack:
		lbrack := p.expect(scan.Lbrack)
		return p.parseArrayType(lbrack, 0)
	case scan.Struct:
		return p.parseStructType()
	case scan.Mul:
		return p.parsePointerType()
	case scan.Func:
		return p.parseFuncType()
	case scan.Interface:
		return p.parseInterfaceType()
	case scan.Map:
		return p.parseMapType()
	case scan.Chan, scan.Arrow:
		return p.parseChanType()
	case scan.Lparen:
		lparen := p.i
		p.next()
		typ := p.parseType()
		p.expect(scan.Rparen)
		return p.f.NewParenExpr(lparen, typ)
	}
	return 0
}

func (p *Parser) parseFuncTypeOrLit() ast.NodeID {
	pos := p.i
	typ := p.parseFuncType()
	if p.tok != scan.Lbrace {
		return typ
	}
	body := p.parseBody()
	return p.f.NewFuncLit(pos, typ, body)
}

func (p *Parser) parseOperand() ast.NodeID {
	switch p.tok {
	case scan.Ident:
		return p.parseIdent()
	case scan.Int, scan.Float, scan.Imag, scan.Char, scan.String:
		x := p.f.NewBasicLit(p.i)
		p.next()
		return x
	case scan.Lparen:
		lparen := p.i
		p.next()
		p.exprLev++
		x := p.parseRHS()
		p.exprLev--
		p.expect(scan.Rparen)
		return p.f.NewParenExpr(lparen, x)
	case scan.Func:
		return p.parseFuncTypeOrLit()
	}
	if typ := p.tryIdentOrType(); typ != 0 {
		return typ
	}
	p.errorExpected("operand")
	return 0
}

func (p *Parser) parseTypeAssertion(x ast.NodeID) ast.NodeID {
	lparen := p.expect(scan.Lparen)
	var typ ast.NodeID
	if p.tok == scan.Type {
		p.next()
	} else {
		typ = p.parseType()
	}
	p.expect(scan.Rparen)
	return p.f.NewTypeAssertExpr(lparen, x, typ)
}

func (p *Parser) parseIndexOrSliceOrInstance(x ast.NodeID) ast.NodeID {
	lbrack := p.expect(scan.Lbrack)
	if p.tok == scan.Rbrack {
		p.errorExpected("operand")
	}
	p.exprLev++
	var index [3]ast.NodeID
	var colons [2]uint32
	if p.tok != scan.Colon {
		index[0] = p.parseRHS()
	}
	ncolons := 0
	m := p.mark()
	switch p.tok {
	case scan.Colon:
		for p.tok == scan.Colon && ncolons < len(colons) {
			colons[ncolons] = p.i
			ncolons++
			p.next()
			if p.tok != scan.Colon && p.tok != scan.Rbrack && p.tok != scan.EOF {
				index[ncolons] = p.parseRHS()
			}
		}
	case scan.Comma:
		p.push(index[0])
		for p.tok == scan.Comma {
			p.next()
			if p.tok != scan.Rbrack && p.tok != scan.EOF {
				p.push(p.parseType())
			}
		}
	}
	p.exprLev--
	p.expect(scan.Rbrack)
	if ncolons > 0 {
		slice3 := uint32(0)
		if ncolons == 2 {
			slice3 = 1
			if index[1] == 0 {
				p.fail(colons[0], "middle index required in 3-index slice")
			}
			if index[2] == 0 {
				p.fail(colons[1], "final index required in 3-index slice")
			}
		}
		return p.f.NewSliceExpr(lbrack, x, index[0], index[1], index[2], slice3)
	}
	if len(p.stack) == m {
		return p.f.NewIndexExpr(lbrack, x, index[0])
	}
	return p.packIndexExpr(x, lbrack, m)
}

func (p *Parser) parseCallOrConversion(fun ast.NodeID) ast.NodeID {
	lparen := p.expect(scan.Lparen)
	p.exprLev++
	m := p.mark()
	ellipsis := ast.NoTok
	for p.tok != scan.Rparen && p.tok != scan.EOF && ellipsis == ast.NoTok {
		p.push(p.parseRHS())
		if p.tok == scan.Ellipsis {
			ellipsis = p.i
			p.next()
		}
		if !p.atComma("argument list", scan.Rparen) {
			break
		}
		p.next()
	}
	p.exprLev--
	p.expectClosing(scan.Rparen, "argument list")
	return p.f.NewCallExpr(lparen, fun, p.list(m), ellipsis)
}

func (p *Parser) parseValue() ast.NodeID {
	if p.tok == scan.Lbrace {
		return p.parseLiteralValue(0)
	}
	return p.parseExpr()
}

func (p *Parser) parseElement() ast.NodeID {
	x := p.parseValue()
	if p.tok == scan.Colon {
		colon := p.i
		p.next()
		x = p.f.NewKeyValueExpr(colon, x, p.parseValue())
	}
	return x
}

func (p *Parser) parseLiteralValue(typ ast.NodeID) ast.NodeID {
	lbrace := p.expect(scan.Lbrace)
	m := p.mark()
	p.exprLev++
	if p.tok != scan.Rbrace {
		for p.tok != scan.Rbrace && p.tok != scan.EOF {
			p.push(p.parseElement())
			if !p.atComma("composite literal", scan.Rbrace) {
				break
			}
			p.next()
		}
	}
	p.exprLev--
	p.expectClosing(scan.Rbrace, "composite literal")
	return p.f.NewCompositeLit(lbrace, typ, p.list(m))
}

func (p *Parser) unparen(x ast.NodeID) ast.NodeID {
	for p.f.Kind[x] == ast.KindParenExpr {
		x = p.f.ParenExpr(x).X()
	}
	return x
}

func (p *Parser) parsePrimaryExpr(x ast.NodeID) ast.NodeID {
	if x == 0 {
		x = p.parseOperand()
	}
	for {
		switch p.tok {
		case scan.Period:
			dot := p.i
			p.next()
			switch p.tok {
			case scan.Ident:
				x = p.f.NewSelectorExpr(dot, x, p.parseIdent())
			case scan.Lparen:
				x = p.parseTypeAssertion(x)
			default:
				p.errorExpected("selector or type assertion")
			}
		case scan.Lbrack:
			x = p.parseIndexOrSliceOrInstance(x)
		case scan.Lparen:
			x = p.parseCallOrConversion(x)
		case scan.Lbrace:
			t := p.unparen(x)
			switch p.f.Kind[t] {
			case ast.KindIdent, ast.KindSelectorExpr, ast.KindIndexExpr, ast.KindIndexListExpr:
				if p.exprLev < 0 {
					return x
				}
			case ast.KindArrayType, ast.KindStructType, ast.KindMapType:
			default:
				return x
			}
			if t != x {
				p.fail(p.f.Tok[t], "cannot parenthesize type in composite literal")
			}
			x = p.parseLiteralValue(x)
		default:
			return x
		}
	}
}

func (p *Parser) parseUnaryExpr() ast.NodeID {
	switch p.tok {
	case scan.Add, scan.Sub, scan.Not, scan.Xor, scan.And, scan.Tilde:
		op := p.i
		p.next()
		return p.f.NewUnaryExpr(op, p.parseUnaryExpr())
	case scan.Arrow:
		arrow := p.i
		p.next()
		x := p.parseUnaryExpr()
		if p.f.Kind[x] == ast.KindChanType {
			typ := x
			dir := uint32(goSend)
			for typ != 0 && dir == goSend {
				c := p.f.ChanType(typ)
				if c.Dir() == goRecv {
					p.fail(c.Arrow(), "expected 'chan'")
				}
				next := c.Arrow()
				p.f.Tok[typ] = arrow
				c.SetArrow(arrow)
				arrow = next
				dir = c.Dir()
				c.SetDir(goRecv)
				typ = c.Value()
				if p.f.Kind[typ] != ast.KindChanType {
					typ = 0
				}
			}
			if dir == goSend {
				p.fail(arrow, "expected channel type")
			}
			return x
		}
		return p.f.NewUnaryExpr(arrow, x)
	case scan.Mul:
		star := p.i
		p.next()
		return p.f.NewStarExpr(star, p.parseUnaryExpr())
	}
	return p.parsePrimaryExpr(0)
}

func (p *Parser) tokPrec() (scan.Kind, int) {
	k := p.tok
	if p.inRHS && k == scan.Assign {
		k = scan.Eql
	}
	return k, k.Token().Precedence()
}

func (p *Parser) parseBinaryExpr(x ast.NodeID, prec1 int) ast.NodeID {
	if x == 0 {
		x = p.parseUnaryExpr()
	}
	for {
		op, oprec := p.tokPrec()
		if oprec < prec1 {
			return x
		}
		pos := p.expect(op)
		y := p.parseBinaryExpr(0, oprec+1)
		x = p.f.NewBinaryExpr(pos, x, y)
	}
}

func (p *Parser) parseExpr() ast.NodeID { return p.parseBinaryExpr(0, token.LowestPrec+1) }

func (p *Parser) parseRHS() ast.NodeID {
	old := p.inRHS
	p.inRHS = true
	x := p.parseExpr()
	p.inRHS = old
	return x
}
