// Package syntax is vxc_parser: it parses a Go file over package scan's tokens into package ast's node store, with
// go/parser's decisions, errors and recovery (see NOTICE); function bodies can stay lazy until ParseBody.
package syntax

import (
	"bytes"
	"fmt"
	"go/build/constraint"
	"go/token"
	"sort"
	"strings"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/scan"
)

// Error is a syntax or lexical error: the byte offset it is reported at and go/parser's message.
type Error struct {
	Offset int
	Msg    string
}

// ParseErrors is the errors of one parse, sorted by offset then message.
type ParseErrors []Error

// Error formats the first error and the count of the others, like go/scanner's ErrorList.
func (l ParseErrors) Error() string {
	switch len(l) {
	case 0:
		return "no errors"
	case 1:
		return fmt.Sprintf("offset %d: %s", l[0].Offset, l[0].Msg)
	}
	return fmt.Sprintf("offset %d: %s (and %d more errors)", l[0].Offset, l[0].Msg, len(l)-1)
}

// Bodies says which function bodies Parse parses.
type Bodies uint8

const (
	// Lazy keeps every function body a BlockStmt with Lazy set and no statements, unless the brackets do not balance.
	Lazy Bodies = iota
	// All parses every body.
	All
)

const maxNestLev = 1e5

type run struct {
	next       uint32
	lead, line uint32
}

type param struct{ name, typ ast.NodeID }

type bailout struct{}

// Parser parses one file at a time into buffers it reuses; it is not safe for concurrent use.
type Parser struct {
	// Bodies selects lazy or eager function bodies.
	Bodies Bodies

	sc       scan.Scanner
	rc       recognizer
	f        ast.File
	runs     []run
	opens    []uint32
	stack    []ast.NodeID
	params   []param
	kinds    []scan.Kind
	errs     ParseErrors
	errLines []int
	scanErrs []scan.Error
	scanNext int
	tf       *token.File
	balanced bool
	lazy     bool
	i        uint32
	tok      scan.Kind
	lead     uint32
	line     uint32
	run      int
	exprLev  int
	nestLev  int
	inRHS    bool
	syncPos  int
	syncCnt  int
}

// Parse parses src into its node store, valid until the next Parse, and returns go/parser's errors for the file: with
// Lazy bodies, only those outside function bodies. A file go/parser would give up on is marked Aborted.
func (p *Parser) Parse(src []byte) (*ast.File, error) {
	if err := p.sc.Scan(src); err != nil {
		return nil, err
	}
	p.f.Reset(src)
	p.f.TokKind, p.f.TokOff, p.f.TokEnd = p.sc.Kinds(), p.sc.Offsets(), p.sc.Ends()
	p.f.LineDirs = p.sc.LineDirectives()
	p.kinds = p.f.TokKind
	p.scanErrs, p.scanNext = p.sc.Errors(), 0
	p.errs, p.errLines, p.tf = p.errs[:0], p.errLines[:0], nil
	p.lines()
	p.prepare()
	p.lazy = p.Bodies == Lazy && p.balanced
	p.f.ResetNames(len(p.kinds))
	p.parse(p.parseFile)
	p.f.SetParents()
	if len(p.errs) == 0 {
		return &p.f, nil
	}
	sort.SliceStable(p.errs, func(a, b int) bool {
		x, y := p.errs[a], p.errs[b]
		return x.Offset < y.Offset || x.Offset == y.Offset && x.Msg < y.Msg
	})
	return &p.f, p.errs
}

// ParseBody parses the statements of a lazy function body of the last parsed file, the BlockStmt id, and returns the
// errors go/parser reports inside it.
func (p *Parser) ParseBody(id ast.NodeID) error {
	return p.ParseBodies([]ast.NodeID{id})
}

// ParseBodies parses the lazy function bodies ids in order, as ParseBody does, setting the parents once; it stops at the
// first body with errors and returns them.
func (p *Parser) ParseBodies(ids []ast.NodeID) error {
	defer p.f.SetParents()
	for _, id := range ids {
		if errs := p.parseLazyBody(id); len(errs) > 0 {
			return append(ParseErrors(nil), errs...)
		}
	}
	return nil
}

func (p *Parser) parseLazyBody(id ast.NodeID) ParseErrors {
	b := p.f.BlockStmt(id)
	if b.Lazy()&1 == 0 {
		return nil
	}
	p.errs, p.errLines = p.errs[:0], p.errLines[:0]
	open := b.Tok()
	p.run = sort.Search(len(p.runs), func(i int) bool { return p.runs[i].next > open })
	p.scanNext = len(p.scanErrs)
	p.i, p.tok = open, scan.Lbrace
	p.lead, p.line = 0, 0
	p.exprLev, p.nestLev, p.inRHS = 0, 0, b.Lazy()&2 != 0
	p.syncPos, p.syncCnt = 0, 0
	p.stack, p.params = p.stack[:0], p.params[:0]
	saved := p.lazy
	p.lazy = false
	p.parse(func() {
		p.next()
		list := p.parseStmtList()
		b.SetList(list)
		b.SetRbrace(p.expect2(scan.Rbrace))
		b.SetLazy(0)
	})
	p.lazy = saved
	return p.errs
}

func (p *Parser) parse(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(bailout); !ok {
				panic(r)
			}
			p.abort()
		}
	}()
	fn()
}

func (p *Parser) abort() {
	p.f.Aborted = true
	end := p.f.TokEnd[p.i]
	if p.i > 0 && p.f.TokEnd[p.i-1] > end {
		end = p.f.TokEnd[p.i-1]
	}
	p.f.ScanEnd = end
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
	lo, hi := 0, len(l)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if l[mid] > off {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

func (p *Parser) prepare() {
	f := &p.f
	n := len(p.kinds)
	if cap(f.Match) < n {
		f.Match = make([]uint32, n)
	}
	f.Match = f.Match[:n]
	match := f.Match
	p.opens, p.runs, p.balanced = p.opens[:0], p.runs[:0], true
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
			if len(p.opens) == 0 || p.kinds[p.opens[len(p.opens)-1]]+(scan.Rparen-scan.Lparen) != k {
				p.balanced = false
				break
			}
			o := p.opens[len(p.opens)-1]
			p.opens = p.opens[:len(p.opens)-1]
			match[o], match[i] = uint32(i), o
		}
		if runStart >= 0 {
			p.runs = append(p.runs, run{next: uint32(i)})
			runStart = -1
		}
	}
	if len(p.opens) > 0 {
		p.balanced = false
	}
	f.Comments = comments
	p.groupComments()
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
		text := p.f.LitText(t)
		if !strings.HasPrefix(text, "//go:build") {
			continue
		}
		if x, err := constraint.Parse(text); err == nil {
			p.f.GoVersion = constraint.GoVersion(x)
		}
	}
}

func (p *Parser) off(t uint32) int { return int(p.f.TokOff[t]) }

func (p *Parser) adjustedLine(off int) int {
	if p.tf == nil {
		p.tf = p.f.TokenFile(token.NewFileSet(), "")
	}
	return p.tf.Position(p.tf.Pos(off)).Line
}

func (p *Parser) error(off int, msg string) {
	line := p.adjustedLine(off)
	if n := len(p.errs); n > 0 && p.errLines[n-1] == line {
		return
	}
	if len(p.errs) > 10 {
		panic(bailout{})
	}
	p.errs = append(p.errs, Error{Offset: off, Msg: msg})
	p.errLines = append(p.errLines, line)
}

func (p *Parser) lit() string {
	switch p.tok {
	case scan.AutoSemi:
		return "\n"
	case scan.Semicolon:
		return ";"
	}
	return p.f.LitText(p.i)
}

func (p *Parser) errorExpected(off int, msg string) {
	msg = "expected " + msg
	if off == p.off(p.i) {
		switch {
		case p.tok == scan.AutoSemi:
			msg += ", found newline"
		case p.tok.Token().IsLiteral():
			msg += ", found " + p.lit()
		default:
			msg += ", found '" + p.tok.Token().String() + "'"
		}
	}
	p.error(off, msg)
}

func (p *Parser) flushScanErrors() {
	for p.scanNext < len(p.scanErrs) && p.scanErrs[p.scanNext].Token <= int(p.i) {
		e := p.scanErrs[p.scanNext]
		p.errs = append(p.errs, Error{Offset: e.Offset, Msg: e.Msg})
		p.errLines = append(p.errLines, p.adjustedLine(e.Offset))
		p.scanNext++
	}
}

func (p *Parser) advanceTo(t uint32) {
	p.i = t
	p.tok = p.kinds[t]
	p.flushScanErrors()
}

func (p *Parser) next() {
	p.lead, p.line = 0, 0
	if p.tok == scan.EOF {
		return
	}
	t := p.i + 1
	if p.kinds[t] == scan.Comment {
		for p.run < len(p.runs) && p.runs[p.run].next <= t {
			p.run++
		}
		r := p.runs[p.run]
		p.run++
		p.lead, p.line = r.lead, r.line
		t = r.next
	}
	p.advanceTo(t)
}

func (p *Parser) start() {
	p.run = 0
	p.lead, p.line = 0, 0
	t := uint32(0)
	if p.kinds[0] == scan.Comment {
		r := p.runs[0]
		p.run = 1
		p.lead = r.lead
		t = r.next
	}
	p.advanceTo(t)
	p.exprLev, p.nestLev, p.inRHS = 0, 0, false
	p.syncPos, p.syncCnt = 0, 0
	p.stack, p.params = p.stack[:0], p.params[:0]
}

func (p *Parser) incNestLev() {
	p.nestLev++
	if p.nestLev > maxNestLev {
		p.error(p.off(p.i), "exceeded max nesting depth")
		panic(bailout{})
	}
}

func (p *Parser) decNestLev() { p.nestLev-- }

func (p *Parser) semi() bool { return p.tok == scan.Semicolon || p.tok == scan.AutoSemi }

func (p *Parser) is(k scan.Kind) bool {
	if k == scan.Semicolon {
		return p.semi()
	}
	return p.tok == k
}

func (p *Parser) expect(k scan.Kind) uint32 {
	t := p.i
	if !p.is(k) {
		p.errorExpected(p.off(t), "'"+k.Token().String()+"'")
	}
	p.next()
	return t
}

func (p *Parser) expect2(k scan.Kind) uint32 {
	t := ast.NoTok
	if p.is(k) {
		t = p.i
	} else {
		p.errorExpected(p.off(p.i), "'"+k.Token().String()+"'")
	}
	p.next()
	return t
}

func (p *Parser) expectClosing(k scan.Kind, context string) uint32 {
	if p.tok != k && p.tok == scan.AutoSemi {
		p.error(p.off(p.i), "missing ',' before newline in "+context)
		p.next()
	}
	return p.expect(k)
}

func (p *Parser) expectSemi() uint32 {
	switch p.tok {
	case scan.Rparen, scan.Rbrace:
		return 0
	case scan.Comma:
		p.errorExpected(p.off(p.i), "';'")
		c := p.line
		p.next()
		return c
	case scan.Semicolon:
		p.next()
		return p.line
	case scan.AutoSemi:
		c := p.line
		p.next()
		return c
	}
	p.errorExpected(p.off(p.i), "';'")
	p.advance(&stmtStart)
	return 0
}

func (p *Parser) atComma(context string, follow scan.Kind) bool {
	if p.tok == scan.Comma {
		return true
	}
	if p.tok != follow {
		msg := "missing ','"
		if p.tok == scan.AutoSemi {
			msg += " before newline"
		}
		p.error(p.off(p.i), msg+" in "+context)
		return true
	}
	return false
}

type tokenSet [256]bool

func set(ks ...scan.Kind) (s tokenSet) {
	for _, k := range ks {
		s[k] = true
	}
	return
}

var (
	stmtStart = set(scan.Break, scan.Const, scan.Continue, scan.Defer, scan.Fallthrough, scan.For, scan.Go, scan.Goto,
		scan.If, scan.Return, scan.Select, scan.Switch, scan.Type, scan.Var)
	declStart = set(scan.Import, scan.Const, scan.Type, scan.Var)
	exprEnd   = set(scan.Comma, scan.Colon, scan.Semicolon, scan.AutoSemi, scan.Rparen, scan.Rbrack, scan.Rbrace)
)

func (p *Parser) advance(to *tokenSet) {
	for ; p.tok != scan.EOF; p.next() {
		if to[p.tok] || p.tok == scan.AutoSemi && to[scan.Semicolon] {
			pos := p.off(p.i) + 1
			if pos == p.syncPos && p.syncCnt < 10 {
				p.syncCnt++
				return
			}
			if pos > p.syncPos {
				p.syncPos = pos
				p.syncCnt = 0
				return
			}
		}
	}
}

func (p *Parser) mark() int { return len(p.stack) }

func (p *Parser) push(id ast.NodeID) { p.stack = append(p.stack, id) }

func (p *Parser) list(mark int) uint32 {
	at := p.f.NewList(p.stack[mark:])
	p.stack = p.stack[:mark]
	return at
}

func (p *Parser) bad(kind func(tok, from, to uint32) ast.NodeID, from, to int) ast.NodeID {
	return kind(ast.NoTok, uint32(from+1), uint32(to+1))
}

func (p *Parser) badExpr(from, to int) ast.NodeID { return p.bad(p.f.NewBadExpr, from, to) }

func (p *Parser) span(id ast.NodeID) (int, int) { return goast.Span(&p.f, id) }

func (p *Parser) posOf(id ast.NodeID) int {
	pos, _ := p.span(id)
	return pos
}

func (p *Parser) endOf(id ast.NodeID) int {
	_, end := p.span(id)
	return end
}

func (p *Parser) parseFile() {
	p.start()
	if len(p.errs) != 0 {
		p.abort()
		return
	}
	root := p.f.NewRoot(ast.NoTok, 0, 0, 0)
	r := p.f.Root(root)
	doc := p.lead
	pkg := p.expect(scan.Package)
	name := p.parseIdent()
	p.expectSemi()
	if len(p.errs) != 0 {
		p.abort()
		return
	}
	m := p.mark()
	for p.tok == scan.Import {
		p.push(p.parseGenDecl(scan.Import))
	}
	prev := scan.Import
	for p.tok != scan.EOF {
		if p.tok == scan.Import && prev != scan.Import {
			p.error(p.off(p.i), "imports must appear before other declarations")
		}
		prev = p.tok
		p.push(p.parseDecl(&declStart))
	}
	p.f.Tok[root] = pkg
	r.SetDoc(doc)
	r.SetName(name)
	r.SetDecls(p.list(m))
}

func (p *Parser) parseDecl(sync *tokenSet) ast.NodeID {
	switch p.tok {
	case scan.Import, scan.Const, scan.Var, scan.Type:
		return p.parseGenDecl(p.tok)
	case scan.Func:
		return p.parseFuncDecl()
	}
	pos := p.off(p.i)
	p.errorExpected(pos, "declaration")
	p.advance(sync)
	return p.bad(p.f.NewBadDecl, pos, p.off(p.i))
}

func (p *Parser) parseGenDecl(keyword scan.Kind) ast.NodeID {
	doc := p.lead
	pos := p.expect(keyword)
	lparen, rparen := ast.NoTok, ast.NoTok
	m := p.mark()
	if p.tok == scan.Lparen {
		lparen = p.i
		p.next()
		for p.tok != scan.Rparen && p.tok != scan.EOF {
			p.push(p.parseSpec(p.lead, keyword))
		}
		rparen = p.expect(scan.Rparen)
		p.expectSemi()
	} else {
		p.push(p.parseSpec(0, keyword))
	}
	return p.f.NewGenDecl(pos, doc, lparen, p.list(m), rparen)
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
		name = p.f.NewIdent(p.i, p.f.Intern(p.i), 0)
		p.next()
	}
	var path ast.NodeID
	switch {
	case p.tok == scan.String:
		path = p.f.NewBasicLit(p.i)
		p.next()
	case p.tok.Token().IsLiteral():
		path = p.f.NewEmptyPath(p.i)
		p.error(p.off(p.i), "import path must be a string")
		p.next()
	default:
		path = p.f.NewEmptyPath(p.i)
		p.error(p.off(p.i), "missing import path")
		p.advance(&exprEnd)
	}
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

func (p *Parser) parseGenericType(s ast.TypeSpec, open uint32, name0, typ0 ast.NodeID) {
	list := p.parseParameterList(name0, typ0, scan.Rbrack, false)
	closing := p.expect(scan.Rbrack)
	s.SetTypeParams(p.f.NewFieldList(open, list, closing))
	if p.tok == scan.Assign {
		s.SetAssign(p.i)
		p.next()
	}
	s.SetType(p.parseType())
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
				p.parseGenericType(s, lbrack, pname, ptype)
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
				return c.Fun(), f.NewParenExpr(c.Tok(), args[0], c.Rparen())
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
	case ast.KindBinaryExpr, ast.KindMisplacedAssign:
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
			p.error(p.off(p.i), "unexpected semicolon or newline before {")
			body = p.parseBody()
			p.expectSemi()
		}
	default:
		p.expectSemi()
	}
	typ := p.f.NewFuncType(pos, tparams, params, results)
	return p.f.NewFuncDecl(pos, doc, recv, name, typ, body)
}

func (p *Parser) parseBody() ast.NodeID {
	open := p.i
	if p.lazy && p.tok == scan.Lbrace {
		closing := p.f.Match[open]
		lazy := uint32(1)
		if p.inRHS {
			lazy |= 2
		}
		p.advanceTo(closing)
		p.next()
		return p.f.NewBlockStmt(open, 0, closing, lazy)
	}
	lbrace := p.expect(scan.Lbrace)
	list := p.parseStmtList()
	rbrace := p.expect2(scan.Rbrace)
	return p.f.NewBlockStmt(lbrace, list, rbrace, 0)
}

func (p *Parser) parseBlockStmt() ast.NodeID {
	lbrace := p.expect(scan.Lbrace)
	list := p.parseStmtList()
	rbrace := p.expect2(scan.Rbrace)
	return p.f.NewBlockStmt(lbrace, list, rbrace, 0)
}

func (p *Parser) parseStmtList() uint32 {
	m := p.mark()
	for p.tok != scan.Case && p.tok != scan.Default && p.tok != scan.Rbrace && p.tok != scan.EOF {
		p.push(p.parseStmt())
	}
	return p.list(m)
}

func (p *Parser) parseIdent() ast.NodeID {
	t := p.i
	if p.tok == scan.Ident {
		id := p.f.NewIdent(t, p.f.Intern(t), 0)
		p.next()
		return id
	}
	p.expect(scan.Ident)
	return p.f.NewIdent(t, ast.Blank, 0)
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

func (p *Parser) parseExprList() uint32 {
	m := p.mark()
	p.push(p.parseExpr())
	for p.tok == scan.Comma {
		p.next()
		p.push(p.parseExpr())
	}
	return p.list(m)
}

func (p *Parser) parseList(inRHS bool) uint32 {
	old := p.inRHS
	p.inRHS = inRHS
	list := p.parseExprList()
	p.inRHS = old
	return list
}

func (p *Parser) parseType() ast.NodeID {
	typ := p.tryIdentOrType()
	if typ == 0 {
		pos := p.off(p.i)
		p.errorExpected(pos, "type")
		p.advance(&exprEnd)
		return p.badExpr(pos, p.off(p.i))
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
		p.error(p.off(p.i), "unexpected comma; expecting ]")
		p.next()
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
	rbrack := p.expect(scan.Rbrack)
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
				p.error(p.off(trailingComma), "unexpected comma; expecting ]")
			}
			length := p.stack[m]
			p.stack = p.stack[:m]
			return x, p.f.NewArrayType(lbrack, length, elt)
		}
	}
	return 0, p.packIndexExpr(x, lbrack, m, rbrack)
}

func (p *Parser) packIndexExpr(x ast.NodeID, lbrack uint32, m int, rbrack uint32) ast.NodeID {
	if len(p.stack)-m == 1 {
		index := p.stack[m]
		p.stack = p.stack[:m]
		return p.f.NewIndexExpr(lbrack, x, index, rbrack)
	}
	return p.f.NewIndexListExpr(lbrack, x, p.list(m), rbrack)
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
			p.error(p.off(p.i), "cannot parenthesize embedded type")
			p.next()
			typ = p.parseQualifiedIdent(0)
			if p.tok == scan.Rparen {
				p.next()
			}
		} else {
			typ = p.parseQualifiedIdent(0)
		}
		typ = p.f.NewStarExpr(star, typ)
	case scan.Lparen:
		p.error(p.off(p.i), "cannot parenthesize embedded type")
		p.next()
		if p.tok == scan.Mul {
			star := p.i
			p.next()
			typ = p.f.NewStarExpr(star, p.parseQualifiedIdent(0))
		} else {
			typ = p.parseQualifiedIdent(0)
		}
		if p.tok == scan.Rparen {
			p.next()
		}
	default:
		pos := p.off(p.i)
		p.errorExpected(pos, "field name or embedded type")
		p.advance(&exprEnd)
		typ = p.badExpr(pos, p.off(p.i))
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
	rbrace := p.expect(scan.Rbrace)
	return p.f.NewStructType(pos, p.f.NewFieldList(lbrace, p.list(m), rbrace))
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
		p.errorExpected(p.off(p.i), "')'")
		p.advance(&exprEnd)
	}
	if typeSetsOK && p.tok == scan.Or && f.typ != 0 {
		f.typ = p.embeddedElem(f.typ)
	}
	return
}

func (p *Parser) parseParameterList(name0, typ0 ast.NodeID, closing scan.Kind, dddok bool) uint32 {
	tparams := closing == scan.Rbrack
	pos0 := p.off(p.i)
	if name0 != 0 {
		pos0 = p.posOf(name0)
	} else if typ0 != 0 {
		pos0 = p.posOf(typ0)
	}
	pm := len(p.params)
	defer func() { p.params = p.params[:pm] }()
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
			var errPos int
			var msg string
			if named == typed {
				errPos = p.off(p.i)
				msg = "missing type constraint"
			} else {
				errPos = pos0
				msg = "missing type parameter name"
				if len(list) == 1 {
					msg += " or invalid array length"
				}
			}
			p.error(errPos, msg)
		}
	} else if named != len(list) {
		errPos := -1
		var typ ast.NodeID
		for i := range list {
			par := &list[len(list)-i-1]
			switch {
			case par.typ != 0:
				typ = par.typ
				if par.name == 0 {
					errPos = p.posOf(typ)
					par.name = p.f.NewIdent(ast.NoTok, ast.Blank, uint32(errPos+1))
				}
			case typ != 0:
				par.typ = typ
			default:
				errPos = p.posOf(par.name)
				par.typ = p.badExpr(errPos, p.off(p.i))
			}
		}
		if errPos >= 0 {
			var msg string
			if named == typed {
				errPos = p.off(p.i)
				if tparams {
					msg = "missing type constraint"
				} else {
					msg = "missing parameter type"
				}
			} else {
				if tparams {
					msg = "missing type parameter name"
					if len(list) == 1 {
						msg += " or invalid array length"
					}
				} else {
					msg = "missing parameter name"
				}
			}
			p.error(errPos, msg)
		}
	}
	first := true
	for i := range list {
		t := list[i].typ
		if p.f.Kind[t] == ast.KindEllipsis && (!dddok || i+1 < len(list)) {
			if first {
				first = false
				if dddok {
					p.error(p.off(p.f.Tok[t]), "can only use ... with final parameter")
				} else {
					p.error(p.off(p.f.Tok[t]), "invalid use of ...")
				}
			}
			pos, end := p.span(t)
			list[i].typ = p.badExpr(pos, end)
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
		p.error(p.off(rbrack), "empty type parameter list")
		return 0
	}
	return p.f.NewFieldList(lbrack, list, rbrack)
}

func (p *Parser) parseParameters(result bool) ast.NodeID {
	if !result || p.tok == scan.Lparen {
		lparen := p.expect(scan.Lparen)
		var list uint32
		if p.tok != scan.Rparen {
			list = p.parseParameterList(0, 0, scan.Rparen, !result)
		}
		rparen := p.expect(scan.Rparen)
		return p.f.NewFieldList(lparen, list, rparen)
	}
	if typ := p.tryIdentOrType(); typ != 0 {
		m := p.mark()
		p.push(p.f.NewField(ast.NoTok, 0, 0, typ, 0, 0))
		return p.f.NewFieldList(ast.NoTok, p.list(m), ast.NoTok)
	}
	return 0
}

func (p *Parser) parseFuncType() ast.NodeID {
	pos := p.expect(scan.Func)
	if p.tok == scan.Lbrack {
		tparams := p.parseTypeParameters()
		if tparams != 0 {
			p.error(p.off(p.f.Tok[tparams]), "function type must have no type parameters")
		}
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
				p.parseParameterList(x0, 0, scan.Rbrack, false)
				p.expect(scan.Rbrack)
				p.error(p.off(lbrack), "interface method must have no type parameters")
				params := p.parseParameters(false)
				results := p.parseParameters(true)
				p.push(x)
				typ = p.f.NewFuncType(ast.NoTok, 0, params, results)
			} else {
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
				rbrack := p.expectClosing(scan.Rbrack, "type argument list")
				typ = p.packIndexExpr(x, lbrack, lm, rbrack)
			}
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
		pos := p.off(p.i)
		p.errorExpected(pos, "~ term or type")
		p.advance(&exprEnd)
		return p.badExpr(pos, p.off(p.i))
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
	rbrace := p.expect(scan.Rbrace)
	return p.f.NewInterfaceType(pos, p.f.NewFieldList(lbrace, p.list(m), rbrace))
}

func (p *Parser) parseMapType() ast.NodeID {
	pos := p.expect(scan.Map)
	p.expect(scan.Lbrack)
	key := p.parseType()
	p.expect(scan.Rbrack)
	return p.f.NewMapType(pos, key, p.parseType())
}

const (
	goSend = 1 << iota
	goRecv
)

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
		p.errorExpected(p.off(closing), "type argument list")
		return p.f.NewIndexExpr(opening, typ, p.badExpr(p.off(opening)+1, p.off(closing)), closing)
	}
	return p.packIndexExpr(typ, opening, m, closing)
}

func (p *Parser) tryIdentOrType() ast.NodeID {
	p.incNestLev()
	defer p.decNestLev()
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
		rparen := p.expect(scan.Rparen)
		return p.f.NewParenExpr(lparen, typ, rparen)
	}
	return 0
}

func (p *Parser) parseFuncTypeOrLit() ast.NodeID {
	pos := p.i
	typ := p.parseFuncType()
	if p.tok != scan.Lbrace {
		return typ
	}
	p.exprLev++
	body := p.parseBody()
	p.exprLev--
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
		rparen := p.expect(scan.Rparen)
		return p.f.NewParenExpr(lparen, x, rparen)
	case scan.Func:
		return p.parseFuncTypeOrLit()
	}
	if typ := p.tryIdentOrType(); typ != 0 {
		return typ
	}
	pos := p.off(p.i)
	p.errorExpected(pos, "operand")
	p.advance(&stmtStart)
	return p.badExpr(pos, p.off(p.i))
}

func (p *Parser) parseTypeAssertion(x ast.NodeID) ast.NodeID {
	lparen := p.expect(scan.Lparen)
	var typ ast.NodeID
	if p.tok == scan.Type {
		p.next()
	} else {
		typ = p.parseType()
	}
	rparen := p.expect(scan.Rparen)
	return p.f.NewTypeAssertExpr(lparen, x, typ, rparen)
}

func (p *Parser) parseIndexOrSliceOrInstance(x ast.NodeID) ast.NodeID {
	lbrack := p.expect(scan.Lbrack)
	if p.tok == scan.Rbrack {
		p.errorExpected(p.off(p.i), "operand")
		rbrack := p.i
		p.next()
		return p.f.NewIndexExpr(lbrack, x, p.badExpr(p.off(rbrack), p.off(rbrack)), rbrack)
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
	rbrack := p.expect(scan.Rbrack)
	if ncolons > 0 {
		slice3 := uint32(0)
		if ncolons == 2 {
			slice3 = 1
			if index[1] == 0 {
				p.error(p.off(colons[0]), "middle index required in 3-index slice")
				index[1] = p.badExpr(p.off(colons[0])+1, p.off(colons[1]))
			}
			if index[2] == 0 {
				p.error(p.off(colons[1]), "final index required in 3-index slice")
				index[2] = p.badExpr(p.off(colons[1])+1, p.off(rbrack))
			}
		}
		return p.f.NewSliceExpr(lbrack, x, index[0], index[1], index[2], slice3, rbrack)
	}
	if len(p.stack) == m {
		return p.f.NewIndexExpr(lbrack, x, index[0], rbrack)
	}
	return p.packIndexExpr(x, lbrack, m, rbrack)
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
	rparen := p.expectClosing(scan.Rparen, "argument list")
	return p.f.NewCallExpr(lparen, fun, p.list(m), ellipsis, rparen)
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
	p.incNestLev()
	defer p.decNestLev()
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
	rbrace := p.expectClosing(scan.Rbrace, "composite literal")
	return p.f.NewCompositeLit(lbrace, typ, p.list(m), rbrace)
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
	n := 0
	defer func() { p.nestLev -= n }()
	for n = 1; ; n++ {
		p.incNestLev()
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
				pos := p.i
				p.errorExpected(p.off(pos), "selector or type assertion")
				if p.tok != scan.Rbrace {
					p.next()
				}
				x = p.f.NewSelectorExpr(dot, x, p.f.NewIdent(pos, ast.Blank, 0))
			}
		case scan.Lbrack:
			x = p.parseIndexOrSliceOrInstance(x)
		case scan.Lparen:
			x = p.parseCallOrConversion(x)
		case scan.Lbrace:
			t := p.unparen(x)
			switch p.f.Kind[t] {
			case ast.KindBadExpr, ast.KindIdent, ast.KindSelectorExpr, ast.KindIndexExpr, ast.KindIndexListExpr:
				if p.exprLev < 0 {
					return x
				}
			case ast.KindArrayType, ast.KindStructType, ast.KindMapType:
			default:
				return x
			}
			if t != x {
				p.error(p.posOf(t), "cannot parenthesize type in composite literal")
			}
			x = p.parseLiteralValue(x)
		default:
			return x
		}
	}
}

func (p *Parser) parseUnaryExpr() ast.NodeID {
	p.incNestLev()
	defer p.decNestLev()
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
					p.errorExpected(p.off(c.Arrow()), "'chan'")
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
				p.errorExpected(p.off(arrow), "channel type")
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
	n := 0
	defer func() { p.nestLev -= n }()
	for n = 1; ; n++ {
		p.incNestLev()
		op, oprec := p.tokPrec()
		if oprec < prec1 {
			return x
		}
		pos := p.expect(op)
		y := p.parseBinaryExpr(0, oprec+1)
		if op != p.kinds[pos] {
			x = p.f.NewMisplacedAssign(pos, x, y)
			continue
		}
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

const (
	basic = iota
	labelOk
	rangeOk
)

var assignOps = set(scan.Define, scan.Assign, scan.AddAssign, scan.SubAssign, scan.MulAssign, scan.QuoAssign, scan.RemAssign,
	scan.AndAssign, scan.OrAssign, scan.XorAssign, scan.ShlAssign, scan.ShrAssign, scan.AndNotAssign)

type rangeClause struct {
	key, value, x ast.NodeID
	tok, rng      uint32
}

func (p *Parser) parseSimpleStmt(mode int) (ast.NodeID, *rangeClause) {
	x := p.parseList(false)
	if assignOps[p.tok] {
		pos, tok := p.i, p.tok
		p.next()
		if mode == rangeOk && p.tok == scan.Range && (tok == scan.Define || tok == scan.Assign) {
			rng := p.i
			p.next()
			lhs := p.f.List(x)
			rc := &rangeClause{tok: pos, rng: rng, x: p.parseRHS()}
			switch len(lhs) {
			case 0:
			case 1:
				rc.key = lhs[0]
			case 2:
				rc.key, rc.value = lhs[0], lhs[1]
			default:
				rc.key = ^ast.NodeID(0)
				rc.value = lhs[len(lhs)-1]
			}
			return 0, rc
		}
		y := p.parseList(true)
		return p.f.NewAssignStmt(pos, x, y), nil
	}
	lhs := p.f.List(x)
	if len(lhs) > 1 {
		p.errorExpected(p.posOf(lhs[0]), "1 expression")
	}
	x0 := lhs[0]
	switch p.tok {
	case scan.Colon:
		colon := p.i
		p.next()
		if mode == labelOk && p.f.Kind[x0] == ast.KindIdent {
			return p.f.NewLabeledStmt(colon, x0, p.parseStmt()), nil
		}
		p.error(p.off(colon), "illegal label declaration")
		return p.bad(p.f.NewBadStmt, p.posOf(x0), p.off(colon)+1), nil
	case scan.Arrow:
		arrow := p.i
		p.next()
		return p.f.NewSendStmt(arrow, x0, p.parseRHS()), nil
	case scan.Inc, scan.Dec:
		s := p.f.NewIncDecStmt(p.i, x0)
		p.next()
		return s, nil
	}
	return p.f.NewExprStmt(ast.NoTok, x0), nil
}

func (p *Parser) parseCallExpr(callType string) ast.NodeID {
	x := p.parseRHS()
	if t := p.unparen(x); t != x {
		p.error(p.posOf(x), fmt.Sprintf("expression in %s must not be parenthesized", callType))
		x = t
	}
	if p.f.Kind[x] == ast.KindCallExpr {
		return x
	}
	if p.f.Kind[x] != ast.KindBadExpr {
		p.error(p.endOf(x), fmt.Sprintf("expression in %s must be function call", callType))
	}
	return 0
}

func (p *Parser) parseGoStmt() ast.NodeID {
	pos := p.expect(scan.Go)
	call := p.parseCallExpr("go")
	p.expectSemi()
	if call == 0 {
		return p.bad(p.f.NewBadStmt, p.off(pos), p.off(pos)+2)
	}
	return p.f.NewGoStmt(pos, call)
}

func (p *Parser) parseDeferStmt() ast.NodeID {
	pos := p.expect(scan.Defer)
	call := p.parseCallExpr("defer")
	p.expectSemi()
	if call == 0 {
		return p.bad(p.f.NewBadStmt, p.off(pos), p.off(pos)+5)
	}
	return p.f.NewDeferStmt(pos, call)
}

func (p *Parser) parseReturnStmt() ast.NodeID {
	pos := p.i
	p.expect(scan.Return)
	var x uint32
	if !p.semi() && p.tok != scan.Rbrace {
		x = p.parseList(true)
	}
	p.expectSemi()
	return p.f.NewReturnStmt(pos, x)
}

func (p *Parser) parseBranchStmt(tok scan.Kind) ast.NodeID {
	pos := p.expect(tok)
	var label ast.NodeID
	if tok == scan.Goto || (tok == scan.Continue || tok == scan.Break) && p.tok == scan.Ident {
		label = p.parseIdent()
	}
	p.expectSemi()
	return p.f.NewBranchStmt(pos, label)
}

func (p *Parser) makeExpr(s ast.NodeID, want string) ast.NodeID {
	if s == 0 {
		return 0
	}
	if p.f.Kind[s] == ast.KindExprStmt {
		return p.f.ExprStmt(s).X()
	}
	found := "simple statement"
	if p.f.Kind[s] == ast.KindAssignStmt {
		found = "assignment"
	}
	pos, end := p.span(s)
	p.error(pos, fmt.Sprintf("expected %s, found %s (missing parentheses around composite literal?)", want, found))
	return p.badExpr(pos, end)
}

func (p *Parser) parseIfHeader() (init, cond ast.NodeID) {
	if p.tok == scan.Lbrace {
		p.error(p.off(p.i), "missing condition in if statement")
		return 0, p.badExpr(p.off(p.i), p.off(p.i))
	}
	prevLev := p.exprLev
	p.exprLev = -1
	if !p.semi() {
		if p.tok == scan.Var {
			p.next()
			p.error(p.off(p.i), "var declaration not allowed in if initializer")
		}
		init, _ = p.parseSimpleStmt(basic)
	}
	var condStmt ast.NodeID
	semi, semiAuto := ast.NoTok, false
	if p.tok != scan.Lbrace {
		if p.semi() {
			semi, semiAuto = p.i, p.tok == scan.AutoSemi
			p.next()
		} else {
			p.expect(scan.Semicolon)
		}
		if p.tok != scan.Lbrace {
			condStmt, _ = p.parseSimpleStmt(basic)
		}
	} else {
		condStmt, init = init, 0
	}
	if condStmt != 0 {
		cond = p.makeExpr(condStmt, "boolean expression")
	} else if semi != ast.NoTok {
		if semiAuto {
			p.error(p.off(semi), "unexpected newline, expecting { after if clause")
		} else {
			p.error(p.off(semi), "missing condition in if statement")
		}
	}
	if cond == 0 {
		cond = p.badExpr(p.off(p.i), p.off(p.i))
	}
	p.exprLev = prevLev
	return init, cond
}

func (p *Parser) parseIfStmt() ast.NodeID {
	p.incNestLev()
	defer p.decNestLev()
	pos := p.expect(scan.If)
	init, cond := p.parseIfHeader()
	body := p.parseBlockStmt()
	var els ast.NodeID
	if p.tok == scan.Else {
		p.next()
		switch p.tok {
		case scan.If:
			els = p.parseIfStmt()
		case scan.Lbrace:
			els = p.parseBlockStmt()
			p.expectSemi()
		default:
			p.errorExpected(p.off(p.i), "if statement or block")
			els = p.bad(p.f.NewBadStmt, p.off(p.i), p.off(p.i))
		}
	} else {
		p.expectSemi()
	}
	return p.f.NewIfStmt(pos, init, cond, body, els)
}

func (p *Parser) parseCaseClause() ast.NodeID {
	pos := p.i
	var list uint32
	if p.tok == scan.Case {
		p.next()
		list = p.parseList(true)
	} else {
		p.expect(scan.Default)
	}
	colon := p.expect(scan.Colon)
	body := p.parseStmtList()
	return p.f.NewCaseClause(pos, list, colon, body)
}

func (p *Parser) isTypeSwitchAssert(x ast.NodeID) bool {
	return p.f.Kind[x] == ast.KindTypeAssertExpr && p.f.TypeAssertExpr(x).Type() == 0
}

func (p *Parser) isTypeSwitchGuard(s ast.NodeID) bool {
	switch p.f.Kind[s] {
	case ast.KindExprStmt:
		return p.isTypeSwitchAssert(p.f.ExprStmt(s).X())
	case ast.KindAssignStmt:
		a := p.f.AssignStmt(s)
		if lhs, rhs := a.Lhs(), a.Rhs(); len(lhs) == 1 && len(rhs) == 1 && p.isTypeSwitchAssert(rhs[0]) {
			switch p.kinds[a.Tok()] {
			case scan.Assign:
				p.error(p.off(a.Tok()), "expected ':=', found '='")
				return true
			case scan.Define:
				return true
			}
		}
	}
	return false
}

func (p *Parser) parseSwitchStmt() ast.NodeID {
	pos := p.expect(scan.Switch)
	var s1, s2 ast.NodeID
	if p.tok != scan.Lbrace {
		prevLev := p.exprLev
		p.exprLev = -1
		if !p.semi() {
			s2, _ = p.parseSimpleStmt(basic)
		}
		if p.semi() {
			p.next()
			s1, s2 = s2, 0
			if p.tok != scan.Lbrace {
				s2, _ = p.parseSimpleStmt(basic)
			}
		}
		p.exprLev = prevLev
	}
	typeSwitch := p.isTypeSwitchGuard(s2)
	lbrace := p.expect(scan.Lbrace)
	m := p.mark()
	for p.tok == scan.Case || p.tok == scan.Default {
		p.push(p.parseCaseClause())
	}
	rbrace := p.expect(scan.Rbrace)
	p.expectSemi()
	body := p.f.NewBlockStmt(lbrace, p.list(m), rbrace, 0)
	if typeSwitch {
		return p.f.NewTypeSwitchStmt(pos, s1, s2, body)
	}
	return p.f.NewSwitchStmt(pos, s1, p.makeExpr(s2, "switch expression"), body)
}

func (p *Parser) parseCommClause() ast.NodeID {
	pos := p.i
	var comm ast.NodeID
	if p.tok == scan.Case {
		p.next()
		lhsList := p.parseList(false)
		lhs := p.f.List(lhsList)
		if p.tok == scan.Arrow {
			if len(lhs) > 1 {
				p.errorExpected(p.posOf(lhs[0]), "1 expression")
			}
			arrow := p.i
			p.next()
			comm = p.f.NewSendStmt(arrow, lhs[0], p.parseRHS())
		} else {
			if tok := p.tok; tok == scan.Assign || tok == scan.Define {
				if len(lhs) > 2 {
					p.errorExpected(p.posOf(lhs[0]), "1 or 2 expressions")
					m := p.mark()
					p.push(lhs[0])
					p.push(lhs[1])
					lhsList = p.list(m)
				}
				at := p.i
				p.next()
				m := p.mark()
				p.push(p.parseRHS())
				comm = p.f.NewAssignStmt(at, lhsList, p.list(m))
			} else {
				if len(lhs) > 1 {
					p.errorExpected(p.posOf(lhs[0]), "1 expression")
				}
				comm = p.f.NewExprStmt(ast.NoTok, lhs[0])
			}
		}
	} else {
		p.expect(scan.Default)
	}
	colon := p.expect(scan.Colon)
	body := p.parseStmtList()
	return p.f.NewCommClause(pos, comm, colon, body)
}

func (p *Parser) parseSelectStmt() ast.NodeID {
	pos := p.expect(scan.Select)
	lbrace := p.expect(scan.Lbrace)
	m := p.mark()
	for p.tok == scan.Case || p.tok == scan.Default {
		p.push(p.parseCommClause())
	}
	rbrace := p.expect(scan.Rbrace)
	p.expectSemi()
	return p.f.NewSelectStmt(pos, p.f.NewBlockStmt(lbrace, p.list(m), rbrace, 0))
}

func (p *Parser) parseForStmt() ast.NodeID {
	pos := p.expect(scan.For)
	var s1, s2, s3 ast.NodeID
	var rc *rangeClause
	if p.tok != scan.Lbrace {
		prevLev := p.exprLev
		p.exprLev = -1
		if !p.semi() {
			if p.tok == scan.Range {
				rng := p.i
				p.next()
				rc = &rangeClause{tok: ast.NoTok, rng: rng, x: p.parseRHS()}
			} else {
				s2, rc = p.parseSimpleStmt(rangeOk)
			}
		}
		if rc == nil && p.semi() {
			p.next()
			s1, s2 = s2, 0
			if !p.semi() {
				s2, _ = p.parseSimpleStmt(basic)
			}
			p.expectSemi()
			if p.tok != scan.Lbrace {
				s3, _ = p.parseSimpleStmt(basic)
			}
		}
		p.exprLev = prevLev
	}
	body := p.parseBlockStmt()
	p.expectSemi()
	if rc != nil {
		if rc.key == ^ast.NodeID(0) {
			p.errorExpected(p.posOf(rc.value), "at most 2 expressions")
			return p.bad(p.f.NewBadStmt, p.off(pos), p.endOf(body))
		}
		return p.f.NewRangeStmt(pos, rc.key, rc.value, rc.tok, rc.rng, rc.x, body)
	}
	return p.f.NewForStmt(pos, s1, p.makeExpr(s2, "boolean or range expression"), s3, body)
}

func (p *Parser) parseStmt() ast.NodeID {
	p.incNestLev()
	defer p.decNestLev()
	switch p.tok {
	case scan.Const, scan.Type, scan.Var:
		return p.f.NewDeclStmt(ast.NoTok, p.parseDecl(&stmtStart))
	case scan.Ident, scan.Int, scan.Float, scan.Imag, scan.Char, scan.String, scan.Func, scan.Lparen,
		scan.Lbrack, scan.Struct, scan.Map, scan.Chan, scan.Interface,
		scan.Add, scan.Sub, scan.Mul, scan.And, scan.Xor, scan.Arrow, scan.Not:
		s, _ := p.parseSimpleStmt(labelOk)
		if p.f.Kind[s] != ast.KindLabeledStmt {
			p.expectSemi()
		}
		return s
	case scan.Go:
		return p.parseGoStmt()
	case scan.Defer:
		return p.parseDeferStmt()
	case scan.Return:
		return p.parseReturnStmt()
	case scan.Break, scan.Continue, scan.Goto, scan.Fallthrough:
		return p.parseBranchStmt(p.tok)
	case scan.Lbrace:
		s := p.parseBlockStmt()
		p.expectSemi()
		return s
	case scan.If:
		return p.parseIfStmt()
	case scan.Switch:
		return p.parseSwitchStmt()
	case scan.Select:
		return p.parseSelectStmt()
	case scan.For:
		return p.parseForStmt()
	case scan.Semicolon, scan.AutoSemi:
		implicit := uint32(0)
		if p.tok == scan.AutoSemi {
			implicit = 1
		}
		s := p.f.NewEmptyStmt(p.i, implicit)
		p.next()
		return s
	case scan.Rbrace:
		return p.f.NewEmptyStmt(p.i, 1)
	}
	pos := p.off(p.i)
	p.errorExpected(pos, "statement")
	p.advance(&stmtStart)
	return p.bad(p.f.NewBadStmt, pos, p.off(p.i))
}
