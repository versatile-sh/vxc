package scan

import (
	"math"
	"unicode/utf8"
)

const (
	clsOther = iota
	clsIdent
	clsDigit
)

var cls = byteTable(func(c byte) uint8 {
	switch {
	case isLetterByte(c):
		return clsIdent
	case isDigitByte(c):
		return clsDigit
	}
	return clsOther
})

func (s *Scanner) scanRef(src []byte) error {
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
	s.runRef()
	if len(s.opens) > 0 {
		s.balanced = false
	}
	s.lookaheadErrors()
	return nil
}

func (s *Scanner) runRef() {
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
