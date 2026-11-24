// Package scan is a Go lexer that writes a flat struct-of-arrays token stream into reused buffers and matches go/scanner token for token.
package scan

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"sort"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/parser/internal/grow"
)

const (
	bytesPerToken = 5
	tokenSlack    = 4
)

var errTooLarge = errors.New("scan: source larger than 4 GiB")

// Error is a lexical error: the byte offset it is reported at, go/scanner's message, and the index of the token being
// scanned when go/scanner reports it.
type Error struct {
	Offset int
	Msg    string
	Token  int
}

// LineDirective is one valid line directive: Next is the offset of the line it applies from, Offset the offset after
// "line ", and Filename the text before the line number, not yet cleaned or joined to the file's directory.
type LineDirective struct {
	Next, Offset, Line, Column int
	Filename                   string
	HasColumn                  bool
}

// Scanner tokenizes one file at a time into buffers it reuses; it is not safe for concurrent use.
type Scanner struct {
	src        []byte
	kind       []Kind
	off        []uint32
	end        []uint32
	errs       []Error
	dirs       []LineDirective
	opens      []uint32
	pairs      []uint32
	comments   []uint32
	balanced   bool
	ch         rune
	offset     int
	rdOffset   int
	insertSemi bool
}

// Scan tokenizes src, replacing the previous result; the last token is EOF. src must stay unchanged until the next Scan.
func (s *Scanner) Scan(src []byte) error {
	if uint64(len(src)) > math.MaxUint32 {
		return errTooLarge
	}
	s.src = src
	s.kind, s.off, s.end, s.errs, s.dirs = s.kind[:0], s.off[:0], s.end[:0], s.errs[:0], s.dirs[:0]
	s.opens, s.pairs, s.comments, s.balanced = s.opens[:0], s.pairs[:0], s.comments[:0], true
	s.reserve(len(src)/bytesPerToken + 16)
	s.rdOffset = 0
	s.next()
	if s.ch == bom {
		s.next()
	}
	s.run()
	if len(s.opens) > 0 {
		s.balanced = false
	}
	s.lookaheadErrors()
	return nil
}

func (s *Scanner) reserve(n int) {
	s.kind, s.off, s.end = grow.To(s.kind, n), grow.To(s.off, n), grow.To(s.end, n)
}

func (s *Scanner) grow(p int) {
	s.reserve(grow.Projected(cap(s.off), p, len(s.src), len(s.src)+tokenSlack))
}

func (s *Scanner) lookaheadErrors() {
	for i, e := range s.errs {
		switch e.Msg {
		case "illegal character NUL", "illegal UTF-8 encoding", "illegal byte order mark":
		default:
			continue
		}
		if e.Offset == 0 {
			s.errs[i].Token = 0
			continue
		}
		x := uint32(e.Offset - 1)
		t := sort.Search(len(s.off), func(j int) bool { return s.off[j] > x }) - 1
		owner := t + 1
		for j := t; j >= 0 && j >= t-2; j-- {
			if s.off[j] <= x && x < s.end[j] {
				owner = j
			}
		}
		t = owner
		s.errs[i].Token = t
	}
}

// Len returns the number of tokens.
func (s *Scanner) Len() int { return len(s.kind) }

// Kinds returns the token kinds; the slice is valid until the next Scan.
func (s *Scanner) Kinds() []Kind { return s.kind }

// Offsets returns the byte offset where each token starts; the slice is valid until the next Scan.
func (s *Scanner) Offsets() []uint32 { return s.off }

// Ends returns the byte offset after each token; the slice is valid until the next Scan.
func (s *Scanner) Ends() []uint32 { return s.end }

// Errors returns the lexical errors in the order go/scanner reports them; the slice is valid until the next Scan.
func (s *Scanner) Errors() []Error { return s.errs }

// LineDirectives returns the valid //line and /*line directives in source order, which go/scanner turns into
// token.File.AddLineColumnInfo calls; the slice is valid until the next Scan.
func (s *Scanner) LineDirectives() []LineDirective { return s.dirs }

// Comments returns the indexes of the comment tokens in order; the slice is valid until the next Scan.
func (s *Scanner) Comments() []uint32 { return s.comments }

// Brackets returns each matched bracket pair as its open and close token indexes, and whether every bracket matched;
// the slice is valid until the next Scan.
func (s *Scanner) Brackets() (pairs []uint32, balanced bool) { return s.pairs, s.balanced }

// Text returns the source bytes of token i without copying; comments and raw strings keep their carriage returns.
func (s *Scanner) Text(i int) []byte { return s.src[s.off[i]:s.end[i]] }

func (s *Scanner) push(k Kind, off, end uint32) {
	s.kind = append(s.kind, k)
	s.off = append(s.off, off)
	s.end = append(s.end, end)
}

func (s *Scanner) emit(k Kind, off, end uint32) {
	s.push(k, off, end)
	if shape[k] != shapeOther {
		s.shaped(k, uint32(len(s.kind)-1))
	}
}

func (s *Scanner) shaped(k Kind, i uint32) {
	switch shape[k] {
	case shapeOpen:
		s.opens = append(s.opens, i)
	case shapeClose:
		s.close(k, i)
	case shapeComment:
		s.comments = append(s.comments, i)
	}
}

func (s *Scanner) close(k Kind, i uint32) {
	n := len(s.opens)
	if n == 0 || s.kind[s.opens[n-1]]+(Rparen-Lparen) != k {
		s.balanced = false
		return
	}
	s.pairs = append(s.pairs, s.opens[n-1], i)
	s.opens = s.opens[:n-1]
}

func (s *Scanner) run() {
	src := s.src
	n := len(src)
	p := s.offset
	read := true
	semi := false
	for {
		if cap(s.off)-len(s.off) < tokenSlack {
			s.grow(p)
		}
		q := p
		if semi {
			for q < n && wsSemi[src[q]] {
				q++
			}
		} else {
			for q < n && wsAny[src[q]] {
				q++
			}
		}
		if q != p {
			p = q
			read = false
		}
		if p >= n {
			if semi {
				s.emit(AutoSemi, uint32(n), uint32(n))
			}
			s.emit(EOF, uint32(n), uint32(n))
			return
		}
		b := src[p]
		k := Illegal
		e := p
		switch cls[b] {
		case clsIdent:
			e = p + 1
			for e < n && idCont[src[e]] {
				e++
			}
			if e < n && (src[e] == 0 || src[e] >= utf8.RuneSelf) {
				e = p
				break
			}
			k = keyword(src[p:e])
		case clsDigit:
			e = p + 1
			if b == '0' && e < n && src[e]|0x20 == 'x' {
				e++
				h := e
				for e < n && hexDigit[src[e]] {
					e++
				}
				if e == h || e < n && (idCont[src[e]] || src[e] == '.' || src[e] >= utf8.RuneSelf) {
					e = p
					break
				}
				k = Int
				break
			}
			for e < n && src[e]-'0' <= 9 {
				e++
			}
			if b == '0' && e > p+1 || e < n && numSlow[src[e]] {
				e = p
				break
			}
			k = Int
		default:
			switch b {
			case '\n':
				s.push(AutoSemi, uint32(p), uint32(p+1))
				semi = false
				p++
				read = false
				continue
			case '"':
				if e = fastString(src, p+1); e > 0 {
					k = String
				} else {
					e = p
				}
			case '`':
				if e = fastRaw(src, p+1); e > 0 {
					k = String
				} else {
					e = p
				}
			case '\'':
				if e = fastRune(src, p); e > 0 {
					k = Char
				} else {
					e = p
				}
			case '/':
				var c1 byte
				if p+1 < n {
					c1 = src[p+1]
				}
				switch c1 {
				case '/', '*':
					ce, nl := fastComment(src, p)
					if ce > 0 {
						s.emit(Comment, uint32(p), uint32(ce))
						p = ce
						read = false
						if semi && nl > 0 {
							s.emit(AutoSemi, uint32(nl), uint32(nl+1))
							semi = false
						}
						continue
					}
				case '=':
					k, e = QuoAssign, p+2
				default:
					k, e = Quo, p+1
				}
			default:
				if k = punct[b]; k != Illegal {
					e = p + 1
				} else {
					k, e = s.operator(src, p, n, b)
				}
			}
		}
		if k == Illegal {
			semi = s.slow(p, read, semi)
			p = s.offset
			read = true
			if s.kind[len(s.kind)-1] == EOF {
				return
			}
			continue
		}
		s.push(k, uint32(p), uint32(e))
		if shape[k] != shapeOther {
			s.shaped(k, uint32(len(s.kind)-1))
		}
		semi = semiKind[k]
		p = e
		read = false
	}
}

func (s *Scanner) operator(src []byte, p, n int, b byte) (Kind, int) {
	var c1 byte
	if p+1 < n {
		c1 = src[p+1]
	}
	switch b {
	case ':':
		if c1 == '=' {
			return Define, p + 2
		}
		return Colon, p + 1
	case '.':
		if c1 >= '0' && c1 <= '9' {
			return Illegal, p
		}
		if c1 == '.' && p+2 < n && src[p+2] == '.' {
			return Ellipsis, p + 3
		}
		return Period, p + 1
	case '=':
		if c1 == '=' {
			return Eql, p + 2
		}
		return Assign, p + 1
	case '!':
		if c1 == '=' {
			return Neq, p + 2
		}
		return Not, p + 1
	case '+':
		switch c1 {
		case '=':
			return AddAssign, p + 2
		case '+':
			return Inc, p + 2
		}
		return Add, p + 1
	case '-':
		switch c1 {
		case '=':
			return SubAssign, p + 2
		case '-':
			return Dec, p + 2
		}
		return Sub, p + 1
	case '*':
		if c1 == '=' {
			return MulAssign, p + 2
		}
		return Mul, p + 1
	case '%':
		if c1 == '=' {
			return RemAssign, p + 2
		}
		return Rem, p + 1
	case '^':
		if c1 == '=' {
			return XorAssign, p + 2
		}
		return Xor, p + 1
	case '<':
		switch c1 {
		case '=':
			return Leq, p + 2
		case '-':
			return Arrow, p + 2
		case '<':
			if p+2 < n && src[p+2] == '=' {
				return ShlAssign, p + 3
			}
			return Shl, p + 2
		}
		return Lss, p + 1
	case '>':
		switch c1 {
		case '=':
			return Geq, p + 2
		case '>':
			if p+2 < n && src[p+2] == '=' {
				return ShrAssign, p + 3
			}
			return Shr, p + 2
		}
		return Gtr, p + 1
	case '&':
		switch c1 {
		case '=':
			return AndAssign, p + 2
		case '&':
			return Land, p + 2
		case '^':
			if p+2 < n && src[p+2] == '=' {
				return AndNotAssign, p + 3
			}
			return AndNot, p + 2
		}
		return And, p + 1
	case '|':
		switch c1 {
		case '=':
			return OrAssign, p + 2
		case '|':
			return Lor, p + 2
		}
		return Or, p + 1
	}
	return Illegal, p
}

func fastString(src []byte, i int) int {
	for {
		i += indexStop(src[i:], '"', '\\', '\n')
		if i >= len(src) {
			return -1
		}
		switch strCls[src[i]] {
		case strQuote:
			return i + 1
		case strBackslash:
			if i+1 >= len(src) || !simple[src[i+1]] && src[i+1] != '"' {
				return -1
			}
			i += 2
		case strWide:
			r, w := utf8.DecodeRune(src[i:])
			if r == utf8.RuneError && w == 1 || r == bom {
				return -1
			}
			i += w
		default:
			return -1
		}
	}
}

func fastRaw(src []byte, i int) int {
	if j := i + indexStop(src[i:], '`', '`', '`'); j < len(src) && src[j] == '`' {
		return j + 1
	}
	j := bytes.IndexByte(src[i:], '`')
	if j < 0 || !clean(src[i:i+j]) {
		return -1
	}
	return i + j + 1
}

func fastRune(src []byte, p int) int {
	if p+2 >= len(src) {
		return -1
	}
	c := src[p+1]
	if c >= 0x20 && c < 0x80 && c != '\'' && c != '\\' && src[p+2] == '\'' {
		return p + 3
	}
	if c == '\\' && p+3 < len(src) && (simple[src[p+2]] || src[p+2] == '\'') && src[p+3] == '\'' {
		return p + 4
	}
	return -1
}

func fastComment(src []byte, p int) (end, nl int) {
	rest := src[p+2:]
	if bytes.HasPrefix(rest, linePrefix) {
		return -1, 0
	}
	if src[p+1] == '/' {
		i := indexStop(rest, '\n', '\n', '\n')
		if i < len(rest) && rest[i] != '\n' {
			j := bytes.IndexByte(rest[i:], '\n')
			if j < 0 {
				j = len(rest) - i
			}
			if !clean(rest[i : i+j]) {
				return -1, 0
			}
			i += j
		}
		return p + 2 + i, 0
	}
	i := bytes.Index(rest, starSlash)
	if i < 0 || !clean(rest[:i]) {
		return -1, 0
	}
	if j := bytes.IndexByte(rest[:i], '\n'); j >= 0 {
		nl = p + 2 + j
	}
	return p + 2 + i + 2, nl
}

var starSlash = []byte("*/")

func clean(b []byte) bool {
	const lo, hi = 0x0101010101010101, 0x8080808080808080
	i := 0
	for ; i+8 <= len(b); i += 8 {
		w := binary.LittleEndian.Uint64(b[i:])
		if w&hi != 0 || (w-lo)&^w&hi != 0 {
			break
		}
	}
	for i < len(b) {
		c := b[i]
		switch {
		case c == 0:
			return false
		case c < utf8.RuneSelf:
			i++
		default:
			r, w := utf8.DecodeRune(b[i:])
			if r == utf8.RuneError && w == 1 || r == bom {
				return false
			}
			i += w
		}
	}
	return true
}
