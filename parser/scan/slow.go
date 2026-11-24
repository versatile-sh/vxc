package scan

import (
	"bytes"
	"fmt"
	"strconv"
	"unicode"
	"unicode/utf8"
)

const (
	bom = 0xFEFF
	eof = -1
)

func (s *Scanner) errorAt(offs int, msg string) {
	s.errs = append(s.errs, Error{Offset: offs, Msg: msg, Token: len(s.kind)})
}

func (s *Scanner) errorf(offs int, format string, args ...any) {
	s.errorAt(offs, fmt.Sprintf(format, args...))
}

func (s *Scanner) next() {
	if s.rdOffset < len(s.src) {
		s.offset = s.rdOffset
		r, w := rune(s.src[s.rdOffset]), 1
		switch {
		case r == 0:
			s.errorAt(s.offset, "illegal character NUL")
		case r >= utf8.RuneSelf:
			r, w = utf8.DecodeRune(s.src[s.rdOffset:])
			if r == utf8.RuneError && w == 1 {
				in := s.src[s.rdOffset:]
				if s.offset == 0 &&
					len(in) >= 2 &&
					(in[0] == 0xFF && in[1] == 0xFE || in[0] == 0xFE && in[1] == 0xFF) {
					s.errorAt(s.offset, "illegal UTF-8 encoding (got UTF-16)")
					s.rdOffset += len(in)
				} else {
					s.errorAt(s.offset, "illegal UTF-8 encoding")
				}
			} else if r == bom && s.offset > 0 {
				s.errorAt(s.offset, "illegal byte order mark")
			}
		}
		s.rdOffset += w
		s.ch = r
		return
	}
	s.offset = len(s.src)
	s.ch = eof
}

func (s *Scanner) peek() byte {
	if s.rdOffset < len(s.src) {
		return s.src[s.rdOffset]
	}
	return 0
}

func lower(ch rune) rune     { return ('a' - 'A') | ch }
func isDecimal(ch rune) bool { return '0' <= ch && ch <= '9' }
func isHex(ch rune) bool     { return '0' <= ch && ch <= '9' || 'a' <= lower(ch) && lower(ch) <= 'f' }

func isLetter(ch rune) bool {
	return 'a' <= lower(ch) && lower(ch) <= 'z' || ch == '_' || ch >= utf8.RuneSelf && unicode.IsLetter(ch)
}

func isDigit(ch rune) bool {
	return isDecimal(ch) || ch >= utf8.RuneSelf && unicode.IsDigit(ch)
}

func digitVal(ch rune) int {
	switch {
	case '0' <= ch && ch <= '9':
		return int(ch - '0')
	case 'a' <= lower(ch) && lower(ch) <= 'f':
		return int(lower(ch) - 'a' + 10)
	}
	return 16
}

func (s *Scanner) scanIdentifier() {
	for isLetter(s.ch) || isDigit(s.ch) {
		s.next()
	}
}

func (s *Scanner) digits(base int, invalid *int) (digsep int) {
	if base <= 10 {
		limit := rune('0' + base)
		for isDecimal(s.ch) || s.ch == '_' {
			ds := 1
			if s.ch == '_' {
				ds = 2
			} else if s.ch >= limit && *invalid < 0 {
				*invalid = s.offset
			}
			digsep |= ds
			s.next()
		}
	} else {
		for isHex(s.ch) || s.ch == '_' {
			ds := 1
			if s.ch == '_' {
				ds = 2
			}
			digsep |= ds
			s.next()
		}
	}
	return
}

func (s *Scanner) scanNumber() Kind {
	offs := s.offset
	var tok Kind
	base := 10
	prefix := rune(0)
	digsep := 0
	invalid := -1

	if s.ch != '.' {
		tok = Int
		if s.ch == '0' {
			s.next()
			switch lower(s.ch) {
			case 'x':
				s.next()
				base, prefix = 16, 'x'
			case 'o':
				s.next()
				base, prefix = 8, 'o'
			case 'b':
				s.next()
				base, prefix = 2, 'b'
			default:
				base, prefix = 8, '0'
				digsep = 1
			}
		}
		digsep |= s.digits(base, &invalid)
	}

	if s.ch == '.' {
		tok = Float
		if prefix == 'o' || prefix == 'b' {
			s.errorAt(s.offset, "invalid radix point in "+litname(prefix))
		}
		s.next()
		digsep |= s.digits(base, &invalid)
	}

	if digsep&1 == 0 {
		s.errorAt(s.offset, litname(prefix)+" has no digits")
	}

	if e := lower(s.ch); e == 'e' || e == 'p' {
		switch {
		case e == 'e' && prefix != 0 && prefix != '0':
			s.errorf(s.offset, "%q exponent requires decimal mantissa", s.ch)
		case e == 'p' && prefix != 'x':
			s.errorf(s.offset, "%q exponent requires hexadecimal mantissa", s.ch)
		}
		s.next()
		tok = Float
		if s.ch == '+' || s.ch == '-' {
			s.next()
		}
		ds := s.digits(10, nil)
		digsep |= ds
		if ds&1 == 0 {
			s.errorAt(s.offset, "exponent has no digits")
		}
	} else if prefix == 'x' && tok == Float {
		s.errorAt(s.offset, "hexadecimal mantissa requires a 'p' exponent")
	}

	if s.ch == 'i' {
		tok = Imag
		s.next()
	}

	lit := string(s.src[offs:s.offset])
	if tok == Int && invalid >= 0 {
		s.errorf(invalid, "invalid digit %q in %s", lit[invalid-offs], litname(prefix))
	}
	if digsep&2 != 0 {
		if i := invalidSep(lit); i >= 0 {
			s.errorAt(offs+i, "'_' must separate successive digits")
		}
	}
	return tok
}

func litname(prefix rune) string {
	switch prefix {
	case 'x':
		return "hexadecimal literal"
	case 'o', '0':
		return "octal literal"
	case 'b':
		return "binary literal"
	}
	return "decimal literal"
}

func invalidSep(x string) int {
	x1 := ' '
	d := '.'
	i := 0
	if len(x) >= 2 && x[0] == '0' {
		x1 = lower(rune(x[1]))
		if x1 == 'x' || x1 == 'o' || x1 == 'b' {
			d = '0'
			i = 2
		}
	}
	for ; i < len(x); i++ {
		p := d
		d = rune(x[i])
		switch {
		case d == '_':
			if p != '0' {
				return i
			}
		case isDecimal(d) || x1 == 'x' && isHex(d):
			d = '0'
		default:
			if p == '_' {
				return i - 1
			}
			d = '.'
		}
	}
	if d == '_' {
		return len(x) - 1
	}
	return -1
}

func (s *Scanner) scanEscape(quote rune) bool {
	offs := s.offset

	var n int
	var base, limit uint32
	switch s.ch {
	case 'a', 'b', 'f', 'n', 'r', 't', 'v', '\\', quote:
		s.next()
		return true
	case '0', '1', '2', '3', '4', '5', '6', '7':
		n, base, limit = 3, 8, 255
	case 'x':
		s.next()
		n, base, limit = 2, 16, 255
	case 'u':
		s.next()
		n, base, limit = 4, 16, unicode.MaxRune
	case 'U':
		s.next()
		n, base, limit = 8, 16, unicode.MaxRune
	default:
		msg := "unknown escape sequence"
		if s.ch < 0 {
			msg = "escape sequence not terminated"
		}
		s.errorAt(offs, msg)
		return false
	}

	var x uint32
	for n > 0 {
		d := uint32(digitVal(s.ch))
		if d >= base {
			msg := fmt.Sprintf("illegal character %#U in escape sequence", s.ch)
			if s.ch < 0 {
				msg = "escape sequence not terminated"
			}
			s.errorAt(s.offset, msg)
			return false
		}
		x = x*base + d
		s.next()
		n--
	}

	if x > limit || 0xD800 <= x && x < 0xE000 {
		s.errorAt(offs, "escape sequence is invalid Unicode code point")
		return false
	}
	return true
}

func (s *Scanner) scanRune() {
	offs := s.offset - 1
	valid := true
	n := 0
	for {
		ch := s.ch
		if ch == '\n' || ch < 0 {
			if valid {
				s.errorAt(offs, "rune literal not terminated")
				valid = false
			}
			break
		}
		s.next()
		if ch == '\'' {
			break
		}
		n++
		if ch == '\\' {
			if !s.scanEscape('\'') {
				valid = false
			}
		}
	}
	if valid && n != 1 {
		s.errorAt(offs, "illegal rune literal")
	}
}

func (s *Scanner) scanString() {
	offs := s.offset - 1
	for {
		ch := s.ch
		if ch == '\n' || ch < 0 {
			s.errorAt(offs, "string literal not terminated")
			break
		}
		s.next()
		if ch == '"' {
			break
		}
		if ch == '\\' {
			s.scanEscape('"')
		}
	}
}

func (s *Scanner) scanRawString() {
	offs := s.offset - 1
	for {
		ch := s.ch
		if ch < 0 {
			s.errorAt(offs, "raw string literal not terminated")
			break
		}
		s.next()
		if ch == '`' {
			break
		}
	}
}

func (s *Scanner) scanComment() int {
	offs := s.offset - 1
	next := -1
	nlOffset := 0

	if s.ch == '/' {
		s.next()
		for s.ch != '\n' && s.ch >= 0 {
			s.next()
		}
		next = s.offset
		if s.ch == '\n' {
			next++
		}
	} else {
		s.next()
		closed := false
		for s.ch >= 0 {
			ch := s.ch
			if ch == '\n' && nlOffset == 0 {
				nlOffset = s.offset
			}
			s.next()
			if ch == '*' && s.ch == '/' {
				s.next()
				next = s.offset
				closed = true
				break
			}
		}
		if !closed {
			s.errorAt(offs, "comment not terminated")
		}
	}

	lit := s.src[offs:s.offset]
	if len(lit) >= 2 && lit[1] == '/' && lit[len(lit)-1] == '\r' {
		lit = lit[:len(lit)-1]
	}
	if next >= 0 && (lit[1] == '*' || offs == 0 || s.src[offs-1] == '\n') && bytes.HasPrefix(lit[2:], linePrefix) {
		s.lineDirective(next, offs, lit)
	}
	return nlOffset
}

var linePrefix = []byte("line ")

func (s *Scanner) lineDirective(next, offs int, text []byte) {
	if text[1] == '*' {
		text = text[:len(text)-2]
	}
	text = text[7:]
	offs += 7

	i, n, ok := trailingDigits(text)
	if i == 0 {
		return
	}
	if !ok {
		s.errorAt(offs+i, "invalid line number: "+string(text[i:]))
		return
	}

	const maxLineCol = 1 << 30
	var line, col int
	i2, n2, ok2 := trailingDigits(text[:i-1])
	if ok2 {
		i, i2 = i2, i
		line, col = n2, n
		if col == 0 || col > maxLineCol {
			s.errorAt(offs+i2, "invalid column number: "+string(text[i2:]))
			return
		}
		text = text[:i2-1]
	} else {
		line = n
	}
	if line == 0 || line > maxLineCol {
		s.errorAt(offs+i, "invalid line number: "+string(text[i:]))
		return
	}
	s.dirs = append(s.dirs, LineDirective{Next: next, Offset: offs, Filename: string(text[:i-1]), Line: line, Column: col, HasColumn: ok2})
}

func trailingDigits(text []byte) (int, int, bool) {
	i := bytes.LastIndexByte(text, ':')
	if i < 0 {
		return 0, 0, false
	}
	n, err := strconv.ParseUint(string(text[i+1:]), 10, 0)
	return i + 1, int(n), err == nil
}

func (s *Scanner) switch2(tok0, tok1 Kind) Kind {
	if s.ch == '=' {
		s.next()
		return tok1
	}
	return tok0
}

func (s *Scanner) switch3(tok0, tok1 Kind, ch2 rune, tok2 Kind) Kind {
	if s.ch == '=' {
		s.next()
		return tok1
	}
	if s.ch == ch2 {
		s.next()
		return tok2
	}
	return tok0
}

func (s *Scanner) switch4(tok0, tok1 Kind, ch2 rune, tok2, tok3 Kind) Kind {
	if s.ch == '=' {
		s.next()
		return tok1
	}
	if s.ch == ch2 {
		s.next()
		if s.ch == '=' {
			s.next()
			return tok3
		}
		return tok2
	}
	return tok0
}

func (s *Scanner) slow(p int, read, semi bool) bool {
	if !read {
		s.rdOffset = p
		s.next()
	}
	s.insertSemi = semi
	insertSemi := false
	var tok Kind
	switch ch := s.ch; {
	case isLetter(ch):
		s.scanIdentifier()
		tok = keyword(s.src[p:s.offset])
		if len(s.src[p:s.offset]) == 1 {
			tok = Ident
		}
		insertSemi = semiKind[tok]
	case isDecimal(ch) || ch == '.' && isDecimal(rune(s.peek())):
		insertSemi = true
		tok = s.scanNumber()
	default:
		s.next()
		switch ch {
		case '"':
			insertSemi = true
			tok = String
			s.scanString()
		case '\'':
			insertSemi = true
			tok = Char
			s.scanRune()
		case '`':
			insertSemi = true
			tok = String
			s.scanRawString()
		case ':':
			tok = s.switch2(Colon, Define)
		case '.':
			tok = Period
			if s.ch == '.' && s.peek() == '.' {
				s.next()
				s.next()
				tok = Ellipsis
			}
		case ',':
			tok = Comma
		case ';':
			tok = Semicolon
		case '(':
			tok = Lparen
		case ')':
			insertSemi = true
			tok = Rparen
		case '[':
			tok = Lbrack
		case ']':
			insertSemi = true
			tok = Rbrack
		case '{':
			tok = Lbrace
		case '}':
			insertSemi = true
			tok = Rbrace
		case '+':
			tok = s.switch3(Add, AddAssign, '+', Inc)
			insertSemi = tok == Inc
		case '-':
			tok = s.switch3(Sub, SubAssign, '-', Dec)
			insertSemi = tok == Dec
		case '*':
			tok = s.switch2(Mul, MulAssign)
		case '/':
			if s.ch == '/' || s.ch == '*' {
				nlOffset := s.scanComment()
				s.emit(Comment, uint32(p), uint32(s.offset))
				if s.insertSemi && nlOffset != 0 {
					s.emit(AutoSemi, uint32(nlOffset), uint32(nlOffset+1))
					return false
				}
				return s.insertSemi
			}
			tok = s.switch2(Quo, QuoAssign)
		case '%':
			tok = s.switch2(Rem, RemAssign)
		case '^':
			tok = s.switch2(Xor, XorAssign)
		case '<':
			if s.ch == '-' {
				s.next()
				tok = Arrow
			} else {
				tok = s.switch4(Lss, Leq, '<', Shl, ShlAssign)
			}
		case '>':
			tok = s.switch4(Gtr, Geq, '>', Shr, ShrAssign)
		case '=':
			tok = s.switch2(Assign, Eql)
		case '!':
			tok = s.switch2(Not, Neq)
		case '&':
			if s.ch == '^' {
				s.next()
				tok = s.switch2(AndNot, AndNotAssign)
			} else {
				tok = s.switch3(And, AndAssign, '&', Land)
			}
		case '|':
			tok = s.switch3(Or, OrAssign, '|', Lor)
		case '~':
			tok = Tilde
		default:
			if ch != bom {
				if ch == '“' || ch == '”' {
					s.errorf(p, "curly quotation mark %q (use neutral %q)", ch, '"')
				} else {
					s.errorf(p, "illegal character %#U", ch)
				}
			}
			insertSemi = s.insertSemi
			tok = Illegal
		}
	}
	s.emit(tok, uint32(p), uint32(s.offset))
	return insertSemi
}
