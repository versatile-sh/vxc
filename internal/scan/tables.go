package scan

const (
	clsOther = iota
	clsIdent
	clsDigit
)

const (
	strPlain = iota
	strQuote
	strBackslash
	strWide
	strStop
)

var (
	cls      [256]uint8
	idCont   [256]bool
	wsAny    [256]bool
	wsSemi   [256]bool
	strCls   [256]uint8
	simple   [256]bool
	semiKind [256]bool
)

func init() {
	for b := range 256 {
		c := byte(b)
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
		digit := c >= '0' && c <= '9'
		switch {
		case letter:
			cls[b] = clsIdent
		case digit:
			cls[b] = clsDigit
		}
		idCont[b] = letter || digit
		wsSemi[b] = c == ' ' || c == '\t' || c == '\r'
		wsAny[b] = wsSemi[b] || c == '\n'
		switch {
		case c == '"':
			strCls[b] = strQuote
		case c == '\\':
			strCls[b] = strBackslash
		case c >= 0x80:
			strCls[b] = strWide
		case c == '\n' || c == 0:
			strCls[b] = strStop
		}
	}
	for _, c := range "abfnrtv\\" {
		simple[c] = true
	}
	for _, k := range []Kind{Ident, Break, Continue, Fallthrough, Return, Int, Float, Imag, Char, String, Rparen, Rbrack, Rbrace, Inc, Dec} {
		semiKind[k] = true
	}
}
