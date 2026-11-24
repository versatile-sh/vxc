// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package printer is vxc_printer: go/printer of Go 1.27.3 ported to the flat node store of parser/ast, so a file
// parsed by vxc_parser prints the bytes gofmt prints without a go/ast tree.
package printer

import (
	"go/build/constraint"
	"go/token"
	"io"
	"strings"
	"text/tabwriter"
	"unicode"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

const (
	maxNewlines = 2
	infinity    = 1 << 30
)

type whiteSpace byte

const (
	ignore   = whiteSpace(0)
	blank    = whiteSpace(' ')
	vtab     = whiteSpace('\v')
	newline  = whiteSpace('\n')
	formfeed = whiteSpace('\f')
	indent   = whiteSpace('>')
	unindent = whiteSpace('<')
)

type pmode int

const (
	noExtraBlank pmode = 1 << iota
	noExtraLinebreak
)

type pos int

func (x pos) IsValid() bool { return x > 0 }

type position struct {
	Offset, Line, Column int
}

func (x position) IsValid() bool { return x.Line > 0 }

type comment struct {
	slash pos
	text  string
}

func (c comment) end() pos { return c.slash + pos(len(c.text)) }

type commentGroup []comment

type commentInfo struct {
	cindex         int
	comment        commentGroup
	commentOffset  int
	commentNewline bool
}

type printer struct {
	mode0  Mode
	file   *source
	sizing bool
	failed bool

	output       []byte
	indent       int
	level        int
	mode         pmode
	endAlignment bool
	impliedSemi  bool
	lastTok      token.Token
	prevOpen     token.Token
	wsbuf        []whiteSpace
	goBuild      []int
	plusBuild    []int

	pos     position
	out     position
	last    position
	linePtr *int

	comments        []commentGroup
	useNodeComments bool

	commentInfo

	cachedPos  pos
	cachedLine int

	walker vx.Walker
}

func (p *printer) commentsHaveNewline(list commentGroup) bool {
	line := p.lineFor(list[0].slash)
	for i, c := range list {
		if i > 0 && p.lineFor(c.slash) != line {
			return true
		}
		if t := c.text; len(t) >= 2 && (t[1] == '/' || strings.Contains(t, "\n")) {
			return true
		}
	}
	return false
}

func (p *printer) nextComment() {
	for p.cindex < len(p.comments) {
		c := p.comments[p.cindex]
		p.cindex++
		if len(c) > 0 {
			p.comment = c
			p.commentOffset = p.posFor(c[0].slash).Offset
			p.commentNewline = p.commentsHaveNewline(c)
			return
		}
	}
	p.commentOffset = infinity
}

func (p *printer) commentBefore(next position) bool {
	return p.commentOffset < next.Offset && (!p.impliedSemi || !p.commentNewline)
}

func (p *printer) commentSizeBefore(next position) int {
	saved := p.commentInfo
	size := 0
	for p.commentBefore(next) {
		for _, c := range p.comment {
			size += len(c.text)
		}
		p.nextComment()
	}
	p.commentInfo = saved
	return size
}

func (p *printer) recordLine(linePtr *int) { p.linePtr = linePtr }

func (p *printer) linesFrom(line int) int { return p.out.Line - line }

func (p *printer) posFor(x pos) position { return p.file.position(x) }

func (p *printer) lineFor(x pos) int {
	if x != p.cachedPos {
		p.cachedPos = x
		p.cachedLine = p.file.position(x).Line
	}
	return p.cachedLine
}

func (p *printer) writeIndent() {
	for range p.indent {
		p.output = append(p.output, '\t')
	}
	p.pos.Offset += p.indent
	p.pos.Column += p.indent
	p.out.Column += p.indent
}

func (p *printer) writeByte(ch byte, n int) {
	if p.endAlignment {
		switch ch {
		case '\t', '\v':
			ch = ' '
		case '\n', '\f':
			ch = '\f'
			p.endAlignment = false
		}
	}
	if p.out.Column == 1 {
		p.writeIndent()
	}
	if p.sizing && (ch == '\n' || ch == '\f') {
		p.failed = true
		return
	}
	for range n {
		p.output = append(p.output, ch)
	}
	p.pos.Offset += n
	if ch == '\n' || ch == '\f' {
		p.pos.Line += n
		p.out.Line += n
		p.pos.Column = 1
		p.out.Column = 1
		return
	}
	p.pos.Column += n
	p.out.Column += n
}

func (p *printer) writeString(at position, s string, isLit bool) {
	if p.out.Column == 1 {
		p.writeIndent()
	}
	if at.IsValid() {
		p.pos = at
	}
	if p.sizing && strings.ContainsAny(s, "\n\f") {
		p.failed = true
		return
	}
	if isLit {
		p.output = append(p.output, tabwriter.Escape)
	}
	p.output = append(p.output, s...)
	nlines := 0
	var li int
	for i := 0; i < len(s); i++ {
		if ch := s[i]; ch == '\n' || ch == '\f' {
			nlines++
			li = i
			p.endAlignment = true
		}
	}
	p.pos.Offset += len(s)
	if nlines > 0 {
		p.pos.Line += nlines
		p.out.Line += nlines
		c := len(s) - li
		p.pos.Column = c
		p.out.Column = c
	} else {
		p.pos.Column += len(s)
		p.out.Column += len(s)
	}
	if isLit {
		p.output = append(p.output, tabwriter.Escape)
	}
	p.last = p.pos
}

func (p *printer) writeCommentPrefix(at, next position, prev *comment, tok token.Token) {
	if len(p.output) == 0 {
		return
	}
	if at.Line == p.last.Line && (prev == nil || prev.text[1] != '/') {
		hasSep := false
		if prev == nil {
			j := 0
			for i, ch := range p.wsbuf {
				switch ch {
				case blank:
					p.wsbuf[i] = ignore
					continue
				case vtab:
					hasSep = true
					continue
				case indent:
					continue
				}
				j = i
				break
			}
			p.writeWhitespace(j)
		}
		if !hasSep {
			sep := byte('\t')
			if at.Line == next.Line {
				sep = ' '
			}
			p.writeByte(sep, 1)
		}
		return
	}
	droppedLinebreak := false
	j := 0
	for i, ch := range p.wsbuf {
		switch ch {
		case blank, vtab:
			p.wsbuf[i] = ignore
			continue
		case indent:
			continue
		case unindent:
			if i+1 < len(p.wsbuf) && p.wsbuf[i+1] == unindent {
				continue
			}
			if tok != token.RBRACE && at.Column == next.Column {
				continue
			}
		case newline, formfeed:
			p.wsbuf[i] = ignore
			droppedLinebreak = prev == nil
		}
		j = i
		break
	}
	p.writeWhitespace(j)
	n := 0
	if at.IsValid() && p.last.IsValid() {
		n = max(at.Line-p.last.Line, 0)
	}
	if p.indent == 0 && droppedLinebreak {
		n++
	}
	if n == 0 && prev != nil && prev.text[1] == '/' {
		n = 1
	}
	if n > 0 {
		p.writeByte('\f', nlimit(n))
	}
}

func isBlank(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > ' ' {
			return false
		}
	}
	return true
}

func commonPrefix(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] && (a[i] <= ' ' || a[i] == '*') {
		i++
	}
	return a[0:i]
}

func trimRight(s string) string { return strings.TrimRightFunc(s, unicode.IsSpace) }

func stripCommonPrefix(lines []string) {
	if len(lines) <= 1 {
		return
	}
	prefix := ""
	prefixSet := false
	if len(lines) > 2 {
		for i, line := range lines[1 : len(lines)-1] {
			if isBlank(line) {
				lines[1+i] = ""
			} else {
				if !prefixSet {
					prefix = line
					prefixSet = true
				}
				prefix = commonPrefix(prefix, line)
			}
		}
	}
	if !prefixSet {
		line := lines[len(lines)-1]
		prefix = commonPrefix(line, line)
	}
	lineOfStars := false
	if p, _, ok := strings.Cut(prefix, "*"); ok {
		prefix = strings.TrimSuffix(p, " ")
		lineOfStars = true
	} else {
		first := lines[0]
		if isBlank(first[2:]) {
			i := len(prefix)
			for n := 0; n < 3 && i > 0 && prefix[i-1] == ' '; n++ {
				i--
			}
			if i == len(prefix) && i > 0 && prefix[i-1] == '\t' {
				i--
			}
			prefix = prefix[0:i]
		} else {
			suffix := make([]byte, len(first))
			n := 2
			for n < len(first) && first[n] <= ' ' {
				suffix[n] = first[n]
				n++
			}
			if n > 2 && suffix[2] == '\t' {
				suffix = suffix[2:n]
			} else {
				suffix[0], suffix[1] = ' ', ' '
				suffix = suffix[0:n]
			}
			prefix = strings.TrimSuffix(prefix, string(suffix))
		}
	}
	last := lines[len(lines)-1]
	closing := "*/"
	before, _, _ := strings.Cut(last, closing)
	if isBlank(before) {
		if lineOfStars {
			closing = " */"
		}
		lines[len(lines)-1] = prefix + closing
	} else {
		prefix = commonPrefix(prefix, last)
	}
	for i, line := range lines {
		if i > 0 && line != "" {
			lines[i] = line[len(prefix):]
		}
	}
}

func (p *printer) writeComment(c comment) {
	text := c.text
	at := p.posFor(c.slash)
	const linePrefix = "//line "
	if strings.HasPrefix(text, linePrefix) && (!at.IsValid() || at.Column == 1) {
		saved := p.indent
		p.indent = 0
		defer func() { p.indent = saved }()
	}
	if text[1] == '/' {
		if constraint.IsGoBuild(text) {
			p.goBuild = append(p.goBuild, len(p.output))
		} else if constraint.IsPlusBuild(text) {
			p.plusBuild = append(p.plusBuild, len(p.output))
		}
		p.writeString(at, trimRight(text), true)
		return
	}
	lines := strings.Split(text, "\n")
	if at.IsValid() && at.Column == 1 && p.indent > 0 {
		for i, line := range lines[1:] {
			lines[1+i] = "   " + line
		}
	}
	stripCommonPrefix(lines)
	for i, line := range lines {
		if i > 0 {
			p.writeByte('\f', 1)
			at = p.pos
		}
		if line != "" {
			p.writeString(at, trimRight(line), true)
		}
	}
}

func (p *printer) writeCommentSuffix(needsLinebreak bool) (wroteNewline, droppedFF bool) {
	for i, ch := range p.wsbuf {
		switch ch {
		case blank, vtab:
			p.wsbuf[i] = ignore
		case indent, unindent:
		case newline, formfeed:
			if needsLinebreak {
				needsLinebreak = false
				wroteNewline = true
			} else {
				if ch == formfeed {
					droppedFF = true
				}
				p.wsbuf[i] = ignore
			}
		}
	}
	p.writeWhitespace(len(p.wsbuf))
	if needsLinebreak {
		p.writeByte('\n', 1)
		wroteNewline = true
	}
	return wroteNewline, droppedFF
}

func (p *printer) containsLinebreak() bool {
	for _, ch := range p.wsbuf {
		if ch == newline || ch == formfeed {
			return true
		}
	}
	return false
}

func (p *printer) intersperseComments(next position, tok token.Token) (wroteNewline, droppedFF bool) {
	var last *comment
	for p.commentBefore(next) {
		list := p.comment
		changed := false
		if tok != token.IDENT &&
			p.lastTok != token.IMPORT &&
			p.posFor(p.comment[0].slash).Column == 1 &&
			p.posFor(p.comment[len(p.comment)-1].end()+1) == next {
			list = formatDocComment(list)
			changed = true
			if len(p.comment) > 0 && len(list) == 0 {
				p.writeCommentPrefix(p.posFor(p.comment[0].slash), next, last, tok)
				p.pos = next
				p.last = next
				p.nextComment()
				return p.writeCommentSuffix(false)
			}
		}
		for i := range list {
			p.writeCommentPrefix(p.posFor(list[i].slash), next, last, tok)
			p.writeComment(list[i])
			last = &list[i]
		}
		if len(p.comment) > 0 && changed {
			last = &p.comment[len(p.comment)-1]
			p.pos = p.posFor(last.end())
			p.last = p.pos
		}
		p.nextComment()
	}
	if last == nil {
		return false, false
	}
	needsLinebreak := false
	if p.mode&noExtraBlank == 0 &&
		last.text[1] == '*' && p.lineFor(last.slash) == next.Line &&
		tok != token.COMMA &&
		(tok != token.RPAREN || p.prevOpen == token.LPAREN) &&
		(tok != token.RBRACK || p.prevOpen == token.LBRACK) {
		if p.containsLinebreak() && p.mode&noExtraLinebreak == 0 && p.level == 0 {
			needsLinebreak = true
		} else {
			p.writeByte(' ', 1)
		}
	}
	if last.text[1] == '/' ||
		tok == token.EOF ||
		tok == token.RBRACE && p.mode&noExtraLinebreak == 0 {
		needsLinebreak = true
	}
	return p.writeCommentSuffix(needsLinebreak)
}

func (p *printer) writeWhitespace(n int) {
	for i := 0; i < n; i++ {
		switch ch := p.wsbuf[i]; ch {
		case ignore:
		case indent:
			p.indent++
		case unindent:
			p.indent = max(p.indent-1, 0)
		case newline, formfeed:
			if i+1 < n && p.wsbuf[i+1] == unindent {
				p.wsbuf[i], p.wsbuf[i+1] = unindent, formfeed
				i--
				continue
			}
			p.writeByte(byte(ch), 1)
		default:
			p.writeByte(byte(ch), 1)
		}
	}
	l := copy(p.wsbuf, p.wsbuf[n:])
	p.wsbuf = p.wsbuf[:l]
}

func nlimit(n int) int { return min(n, maxNewlines) }

func mayCombine(prev token.Token, next byte) bool {
	switch prev {
	case token.INT:
		return next == '.'
	case token.ADD:
		return next == '+'
	case token.SUB:
		return next == '-'
	case token.QUO:
		return next == '*'
	case token.LSS:
		return next == '-' || next == '<'
	case token.AND:
		return next == '&' || next == '^'
	}
	return false
}

func (p *printer) setPos(x pos) {
	if x.IsValid() {
		p.pos = p.posFor(x)
	}
}

func (p *printer) trackOpen() {
	switch p.lastTok {
	case token.ILLEGAL:
	case token.LPAREN, token.LBRACK:
		p.prevOpen = p.lastTok
	default:
		p.prevOpen = token.ILLEGAL
	}
}

func (p *printer) print(args ...any) {
	if p.failed {
		return
	}
	for _, arg := range args {
		p.trackOpen()
		switch x := arg.(type) {
		case pmode:
			p.mode ^= x
		case whiteSpace:
			if x == ignore {
				continue
			}
			p.wsbuf = append(p.wsbuf, x)
			if x == newline || x == formfeed {
				p.impliedSemi = false
			}
			p.lastTok = token.ILLEGAL
		case token.Token:
			s := x.String()
			if mayCombine(p.lastTok, s[0]) {
				p.wsbuf = append(p.wsbuf[:0], ' ')
			}
			impliedSemi := false
			switch x {
			case token.BREAK, token.CONTINUE, token.FALLTHROUGH, token.RETURN,
				token.INC, token.DEC, token.RPAREN, token.RBRACK, token.RBRACE:
				impliedSemi = true
			}
			p.lastTok = x
			p.emit(s, false, impliedSemi)
		}
	}
}

func (p *printer) printWord(data string, tok token.Token, isLit bool) {
	if p.failed {
		return
	}
	p.trackOpen()
	p.lastTok = tok
	p.emit(data, isLit, true)
}

func (p *printer) emit(data string, isLit, impliedSemi bool) {
	next := p.pos
	wroteNewline, droppedFF := p.flush(next, p.lastTok)
	if !p.impliedSemi {
		n := nlimit(next.Line - p.pos.Line)
		if wroteNewline && n == maxNewlines {
			n = maxNewlines - 1
		}
		if n > 0 {
			ch := byte('\n')
			if droppedFF {
				ch = '\f'
			}
			p.writeByte(ch, n)
			impliedSemi = false
		}
	}
	if p.linePtr != nil {
		*p.linePtr = p.out.Line
		p.linePtr = nil
	}
	p.writeString(next, data, isLit)
	p.impliedSemi = impliedSemi
}

func (p *printer) flush(next position, tok token.Token) (wroteNewline, droppedFF bool) {
	if p.commentBefore(next) {
		return p.intersperseComments(next, tok)
	}
	p.writeWhitespace(len(p.wsbuf))
	return false, false
}

type trimmer struct {
	output io.Writer
	state  int
	space  []byte
}

const (
	inSpace = iota
	inEscape
	inText
)

func (p *trimmer) resetSpace() {
	p.state = inSpace
	p.space = p.space[0:0]
}

var aNewline = []byte("\n")

func (p *trimmer) Write(data []byte) (n int, err error) {
	m := 0
	var b byte
	for n, b = range data {
		if b == '\v' {
			b = '\t'
		}
		switch p.state {
		case inSpace:
			switch b {
			case '\t', ' ':
				p.space = append(p.space, b)
			case '\n', '\f':
				p.resetSpace()
				_, err = p.output.Write(aNewline)
			case tabwriter.Escape:
				_, err = p.output.Write(p.space)
				p.state = inEscape
				m = n + 1
			default:
				_, err = p.output.Write(p.space)
				p.state = inText
				m = n
			}
		case inEscape:
			if b == tabwriter.Escape {
				_, err = p.output.Write(data[m:n])
				p.resetSpace()
			}
		case inText:
			switch b {
			case '\t', ' ':
				_, err = p.output.Write(data[m:n])
				p.resetSpace()
				p.space = append(p.space, b)
			case '\n', '\f':
				_, err = p.output.Write(data[m:n])
				p.resetSpace()
				if err == nil {
					_, err = p.output.Write(aNewline)
				}
			case tabwriter.Escape:
				_, err = p.output.Write(data[m:n])
				p.state = inEscape
				m = n + 1
			}
		}
		if err != nil {
			return n, err
		}
	}
	n = len(data)
	switch p.state {
	case inEscape, inText:
		_, err = p.output.Write(data[m:n])
		p.resetSpace()
	}
	return n, err
}

// Mode controls the printer: RawFormat prints without the tabwriter, as go/printer's nodeSize does.
type Mode uint

// RawFormat skips the tabwriter and the trimmer's alignment.
const RawFormat Mode = 1 << iota

func newPrinter(mode Mode, file *source) *printer {
	return &printer{
		mode0:     mode,
		file:      file,
		pos:       position{Line: 1, Column: 1},
		out:       position{Line: 1, Column: 1},
		wsbuf:     make([]whiteSpace, 0, 16),
		cachedPos: -1,
	}
}

func (p *printer) finish(output io.Writer) error {
	p.impliedSemi = false
	p.flush(position{Offset: infinity, Line: infinity}, token.EOF)
	p.fixGoBuildLines()
	t := &p.file.trim
	t.output, t.state, t.space = output, inSpace, t.space[:0]
	output = t
	var tw *tabwriter.Writer
	if p.mode0&RawFormat == 0 {
		if p.file.tw == nil {
			p.file.tw = new(tabwriter.Writer)
		}
		tw = p.file.tw.Init(output, 0, 8, 1, ' ', tabwriter.DiscardEmptyColumns|tabwriter.TabIndent)
		output = tw
	}
	if _, err := output.Write(p.output); err != nil {
		return err
	}
	if tw != nil {
		err := tw.Flush()
		if cap(p.output) > keptOutputBytes {
			p.file.tw = nil
		}
		return err
	}
	return nil
}

func (p *printer) printNode(id vx.NodeID) {
	p.useNodeComments = p.comments == nil
	p.nextComment()
	f := p.file.f
	switch k := f.Kind[id]; {
	case k == vx.KindRoot:
		p.fileNode(id)
	case isStmt(k):
		if k == vx.KindLabeledStmt {
			p.indent = 1
		}
		p.stmt(id, false)
	case k == vx.KindGenDecl || k == vx.KindFuncDecl || k == vx.KindBadDecl:
		p.decl(id)
	case k == vx.KindImportSpec || k == vx.KindValueSpec || k == vx.KindTypeSpec:
		p.spec(id, 1, false)
	default:
		p.expr(id)
	}
}

func isStmt(k vx.Kind) bool { return k >= vx.KindBadStmt && k <= vx.KindRangeStmt }
