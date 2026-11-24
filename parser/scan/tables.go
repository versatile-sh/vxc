package scan

import "strings"

const (
	clsOther = iota
	clsIdent
	clsDigit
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

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func byteTable[T any](f func(c byte) T) (t [256]T) {
	for b := range t {
		t[b] = f(byte(b))
	}
	return
}

var (
	cls = byteTable(func(c byte) uint8 {
		switch {
		case isLetterByte(c):
			return clsIdent
		case isDigitByte(c):
			return clsDigit
		}
		return clsOther
	})
	idCont = byteTable(func(c byte) bool { return isLetterByte(c) || isDigitByte(c) })
	wsSemi = byteTable(func(c byte) bool { return c == ' ' || c == '\t' || c == '\r' })
	wsAny  = byteTable(func(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' })
	strCls = byteTable(func(c byte) uint8 {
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

var hexDigit = byteTable(func(c byte) bool { return isDigitByte(c) || c|0x20 >= 'a' && c|0x20 <= 'f' })
