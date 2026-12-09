package gomod

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type position struct {
	line, col int
}

type tokenKind int

const (
	tokEOF tokenKind = -(iota + 1)
	tokEOLComment
	tokIdent
	tokString
	tokComment
)

func (k tokenKind) isEOL() bool {
	return k == tokEOF || k == tokEOLComment || k == '\n'
}

type token struct {
	kind tokenKind
	pos  position
	text string
}

type node struct {
	pos      position
	tokens   []string
	before   []string
	marked   bool
	trailing string
	block    bool
	lines    []*node
}

func (n *node) suffix(t token) {
	if t.kind == tokEOLComment {
		n.trailing = t.text
	}
}

func (n *node) annotated() bool {
	return n.marked || n.trailing != ""
}

type lexer struct {
	file  string
	data  []byte
	off   int
	pos   position
	start int
	tok   token
	err   *Error
}

func (lx *lexer) fail(msg string) {
	if lx.err == nil {
		lx.err = &Error{File: lx.file, Line: lx.pos.line, Col: lx.pos.col, Err: errors.New(msg)}
	}
	lx.off = len(lx.data)
	lx.tok = token{kind: tokEOF, pos: lx.pos}
}

func (lx *lexer) eof() bool {
	return lx.off >= len(lx.data)
}

func (lx *lexer) peekRune() rune {
	if lx.eof() {
		return 0
	}
	r, _ := utf8.DecodeRune(lx.data[lx.off:])
	return r
}

func (lx *lexer) hasPrefix(p string) bool {
	return bytes.HasPrefix(lx.data[lx.off:], []byte(p))
}

func (lx *lexer) readRune() rune {
	r, size := utf8.DecodeRune(lx.data[lx.off:])
	lx.off += size
	if r == '\n' {
		lx.pos.line++
		lx.pos.col = 1
	} else {
		lx.pos.col++
	}
	return r
}

func (lx *lexer) begin() {
	lx.start = lx.off
	lx.tok = token{pos: lx.pos}
}

func (lx *lexer) end(kind tokenKind) {
	text := string(lx.data[lx.start:lx.off])
	if kind == tokComment || kind == tokEOLComment {
		if strings.HasSuffix(text, "\r\n") {
			text = text[:len(text)-2]
		} else {
			text = strings.TrimSuffix(text, "\n")
		}
	}
	lx.tok.kind = kind
	lx.tok.text = text
}

func (lx *lexer) next() {
	for !lx.eof() {
		c := lx.peekRune()
		if c == ' ' || c == '\t' || c == '\r' {
			lx.readRune()
			continue
		}
		if lx.hasPrefix("//") {
			lx.begin()
			nl := bytes.LastIndexByte(lx.data[:lx.off], '\n')
			trailing := len(bytes.TrimSpace(lx.data[nl+1:lx.off])) > 0
			lx.readRune()
			lx.readRune()
			for !lx.eof() && lx.readRune() != '\n' {
			}
			if trailing {
				lx.end(tokEOLComment)
			} else {
				lx.end(tokComment)
			}
			return
		}
		if lx.hasPrefix("/*") {
			lx.fail("mod files must use // comments (not /* */ comments)")
			return
		}
		break
	}
	lx.begin()
	if lx.eof() {
		lx.end(tokEOF)
		return
	}
	switch c := lx.peekRune(); c {
	case '\n', '(', ')', '[', ']', '{', '}', ',':
		lx.readRune()
		lx.end(tokenKind(c))
		return
	case '"', '`':
		lx.quoted(c)
		return
	}
	if c := lx.peekRune(); !isIdent(c) {
		lx.fail(fmt.Sprintf("unexpected input character %#q", c))
		return
	}
	for isIdent(lx.peekRune()) {
		if lx.hasPrefix("//") {
			break
		}
		if lx.hasPrefix("/*") {
			lx.fail("mod files must use // comments (not /* */ comments)")
			return
		}
		lx.readRune()
	}
	lx.end(tokIdent)
}

func (lx *lexer) quoted(quote rune) {
	lx.readRune()
	for {
		if lx.eof() {
			lx.pos = lx.tok.pos
			lx.fail("unexpected EOF in string")
			return
		}
		if lx.peekRune() == '\n' {
			lx.fail("unexpected newline in string")
			return
		}
		c := lx.readRune()
		if c == quote {
			break
		}
		if c == '\\' && quote != '`' {
			if lx.eof() {
				lx.pos = lx.tok.pos
				lx.fail("unexpected EOF in string")
				return
			}
			lx.readRune()
		}
	}
	lx.end(tokString)
}

func isIdent(c rune) bool {
	switch c {
	case ' ', '(', ')', '[', ']', '{', '}', ',':
		return false
	default:
		return !unicode.IsSpace(c) && unicode.IsPrint(c)
	}
}

type parser struct {
	lx    lexer
	stmts []*node
}

func parse(file string, data []byte) ([]*node, error) {
	p := &parser{lx: lexer{file: file, data: data, pos: position{line: 1, col: 1}}}
	p.lx.next()
	p.file()
	if p.lx.err != nil {
		return nil, ErrorList{p.lx.err}
	}
	return p.stmts, nil
}

func (p *parser) peek() tokenKind {
	return p.lx.tok.kind
}

func (p *parser) lex() token {
	t := p.lx.tok
	p.lx.next()
	return t
}

func (p *parser) file() {
	var before []string
	for {
		switch p.peek() {
		case '\n':
			p.lex()
			before = nil
		case tokComment:
			before = append(before, p.lex().text)
		case tokEOF:
			return
		default:
			n := p.stmt()
			if len(before) > 0 {
				n.before, n.marked = before, true
				before = nil
			}
			p.stmts = append(p.stmts, n)
		}
	}
}

func (p *parser) stmt() *node {
	first := p.lex()
	n := &node{pos: first.pos, tokens: []string{first.text}}
	for {
		t := p.lex()
		switch {
		case t.kind.isEOL():
			n.suffix(t)
			return n
		case t.kind == '(':
			next := p.peek()
			switch {
			case next.isEOL():
				p.block(n)
				return n
			case next == ')':
				p.lex()
				if p.peek().isEOL() {
					p.lex()
					n.block = true
					return n
				}
				n.tokens = append(n.tokens, "(", ")")
			default:
				n.tokens = append(n.tokens, "(")
			}
		default:
			n.tokens = append(n.tokens, t.text)
		}
	}
}

func (p *parser) block(n *node) {
	n.block = true
	var comments []string
	entries, blank := 0, false
	for {
		switch p.peek() {
		case tokEOLComment:
			p.lex()
		case '\n':
			p.lex()
			if entries == 0 && len(n.lines) > 0 || entries > 0 && !blank {
				entries++
				blank = true
			}
		case tokComment:
			comments = append(comments, p.lex().text)
			entries++
			blank = false
		case tokEOF:
			p.lx.fail(fmt.Sprintf("syntax error (unterminated block started at %s:%d:%d)", p.lx.file, n.pos.line, n.pos.col))
			return
		case ')':
			p.lex()
			if !p.peek().isEOL() {
				p.lx.fail("syntax error (expected newline after closing paren)")
			}
			p.lex()
			return
		default:
			l := p.line()
			l.before, l.marked = comments, entries > 0
			n.lines = append(n.lines, l)
			comments, entries, blank = nil, 0, false
		}
	}
}

func (p *parser) line() *node {
	first := p.lex()
	n := &node{pos: first.pos, tokens: []string{first.text}}
	for {
		t := p.lex()
		if t.kind.isEOL() {
			n.suffix(t)
			return n
		}
		n.tokens = append(n.tokens, t.text)
	}
}

// Error is one problem in a go.mod or go.work file, at a line and, past the first rune, a column.
type Error struct {
	File    string
	Line    int
	Col     int
	Verb    string
	ModPath string
	Err     error
}

// Error formats the problem as the go command prints it: file, line, column past 1, directive and module path.
func (e *Error) Error() string {
	var pos string
	switch {
	case e.Col > 1:
		pos = fmt.Sprintf("%s:%d:%d: ", e.File, e.Line, e.Col)
	case e.Line > 0:
		pos = fmt.Sprintf("%s:%d: ", e.File, e.Line)
	case e.File != "":
		pos = e.File + ": "
	}
	var directive string
	switch {
	case e.ModPath != "":
		directive = e.Verb + " " + e.ModPath + ": "
	case e.Verb != "":
		directive = e.Verb + ": "
	}
	return pos + directive + e.Err.Error()
}

// Unwrap returns the underlying problem.
func (e *Error) Unwrap() error {
	return e.Err
}

// ErrorList is every problem of one file, one per line in its message.
type ErrorList []*Error

// Error joins the problems with newlines.
func (l ErrorList) Error() string {
	msgs := make([]string, len(l))
	for i, e := range l {
		msgs[i] = e.Error()
	}
	return strings.Join(msgs, "\n")
}
