package scan

import "strings"

const (
	leadSlow = iota
	leadIdent
	leadDigit
	leadNewline
	leadPunct
	leadOpen
	leadClose
	leadOperator
	leadQuote
	leadRaw
	leadRune
	leadSlash
)

const (
	shapeOther = iota
	shapeOpen
	shapeClose
	shapeComment
)

const (
	strPlain = iota
	strQuote
	strBackslash
	strWide
	strStop
)

func isLetterByte(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }

func oneIf(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func byteTable[T any](f func(c byte) T) (t [256]T) {
	for b := range t {
		t[b] = f(byte(b))
	}
	return
}

var (
	lead = byteTable(func(c byte) uint8 {
		switch {
		case isLetterByte(c):
			return leadIdent
		case isDigitByte(c):
			return leadDigit
		}
		switch c {
		case '\n':
			return leadNewline
		case ',', ';', '~':
			return leadPunct
		case '(', '[', '{':
			return leadOpen
		case ')', ']', '}':
			return leadClose
		case ':', '.', '=', '!', '+', '-', '*', '%', '^', '<', '>', '&', '|':
			return leadOperator
		case '"':
			return leadQuote
		case '`':
			return leadRaw
		case '\'':
			return leadRune
		case '/':
			return leadSlash
		}
		return leadSlow
	})
	idCont = byteTable(func(c byte) bool { return isLetterByte(c) || isDigitByte(c) })
	wsSemi = byteTable(func(c byte) bool { return c == ' ' || c == '\t' || c == '\r' })
	wsAny  = byteTable(func(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' })

	wsSemiStep = byteTable(func(c byte) uint8 { return oneIf(wsSemi[c]) })
	wsAnyStep  = byteTable(func(c byte) uint8 { return oneIf(wsAny[c]) })
	strCls     = byteTable(func(c byte) uint8 {
		switch {
		case c == '"':
			return strQuote
		case c == '\\':
			return strBackslash
		case c >= 0x80:
			return strWide
		case c == '\n' || c == 0:
			return strStop
		}
		return strPlain
	})
	simple  = byteTable(func(c byte) bool { return c != 0 && strings.IndexByte("abfnrtv\\", c) >= 0 })
	numSlow = byteTable(func(c byte) bool { return strings.IndexByte(".eEpPiI_xXoObB", c) >= 0 })
	punct   = byteTable(func(c byte) Kind {
		switch c {
		case '(':
			return Lparen
		case ')':
			return Rparen
		case '{':
			return Lbrace
		case '}':
			return Rbrace
		case '[':
			return Lbrack
		case ']':
			return Rbrack
		case ',':
			return Comma
		case ';':
			return Semicolon
		case '~':
			return Tilde
		}
		return Illegal
	})
	shape = byteTable(func(c byte) uint8 {
		switch Kind(c) {
		case Lparen, Lbrack, Lbrace:
			return shapeOpen
		case Rparen, Rbrack, Rbrace:
			return shapeClose
		case Comment:
			return shapeComment
		}
		return shapeOther
	})
	semiKind = byteTable(func(c byte) bool {
		switch Kind(c) {
		case Ident, Break, Continue, Fallthrough, Return, Int, Float, Imag, Char, String, Rparen, Rbrack, Rbrace, Inc, Dec:
			return true
		}
		return false
	})
)

var (
	op1 = byteTable(func(c byte) Kind {
		return map[byte]Kind{':': Colon, '.': Period, '=': Assign, '!': Not, '+': Add, '-': Sub, '*': Mul, '%': Rem, '^': Xor, '<': Lss, '>': Gtr, '&': And, '|': Or}[c]
	})
	opEq = byteTable(func(c byte) Kind {
		return map[byte]Kind{':': Define, '=': Eql, '!': Neq, '+': AddAssign, '-': SubAssign, '*': MulAssign, '%': RemAssign, '^': XorAssign, '<': Leq, '>': Geq, '&': AndAssign, '|': OrAssign}[c]
	})
	opDouble = byteTable(func(c byte) Kind {
		return map[byte]Kind{'+': Inc, '-': Dec, '<': Shl, '>': Shr, '&': Land, '|': Lor}[c]
	})
	opDoubleEq = byteTable(func(c byte) Kind { return map[byte]Kind{'<': ShlAssign, '>': ShrAssign}[c] })
)

var kwInitial = byteTable(func(c byte) bool { return strings.IndexByte("bcdefgimprstv", c) >= 0 })

var hexDigit = byteTable(func(c byte) bool { return isDigitByte(c) || c|0x20 >= 'a' && c|0x20 <= 'f' })
