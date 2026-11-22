package scan

import (
	"fmt"
	"go/scanner"
	"go/token"
	"unicode/utf8"
)

type goTok struct {
	off int
	tok token.Token
	lit string
}

func stdScan(src []byte) ([]goTok, []Error) {
	fset := token.NewFileSet()
	file := fset.AddFile("", -1, len(src))
	var errs []Error
	var toks []goTok
	var s scanner.Scanner
	s.Init(file, src, func(pos token.Position, msg string) {
		errs = append(errs, Error{Offset: pos.Offset, Msg: msg, Token: len(toks)})
	}, scanner.ScanComments)
	for {
		pos, tok, lit := s.Scan()
		toks = append(toks, goTok{file.Offset(pos), tok, lit})
		if tok == token.EOF {
			return toks, errs
		}
	}
}

func stripCR(b []byte, comment bool) []byte {
	c := make([]byte, len(b))
	i := 0
	for j, ch := range b {
		if ch != '\r' || comment && i > len("/*") && c[i-1] == '*' && j+1 < len(b) && b[j+1] == '/' {
			c[i] = ch
			i++
		}
	}
	return c[:i]
}

func hasCR(b []byte) bool {
	for _, c := range b {
		if c == '\r' {
			return true
		}
	}
	return false
}

func literal(s *Scanner, i int) string {
	k := s.Kinds()[i]
	text := s.Text(i)
	switch {
	case k == Semicolon:
		return ";"
	case k == AutoSemi:
		return "\n"
	case k == Illegal:
		r, _ := utf8.DecodeRune(text)
		return string(r)
	case k == Comment:
		if len(text) >= 2 && text[1] == '/' && text[len(text)-1] == '\r' {
			text = text[:len(text)-1]
		}
		if hasCR(text) {
			text = stripCR(text, text[1] == '*')
		}
		return string(text)
	case k == String && text[0] == '`':
		if hasCR(text) {
			text = stripCR(text, false)
		}
		return string(text)
	case k == Ident || k == Int || k == Float || k == Imag || k == Char || k == String || k.Token().IsKeyword():
		return string(text)
	}
	return ""
}

type compared struct {
	tokens int
	diff   string
}

func compare(s *Scanner, src []byte) compared {
	want, wantErrs := stdScan(src)
	if err := s.Scan(src); err != nil {
		return compared{diff: err.Error()}
	}
	c := compared{tokens: len(want)}
	if s.Len() != len(want) {
		c.diff = fmt.Sprintf("token count %d, want %d", s.Len(), len(want))
	}
	for i := 0; c.diff == "" && i < len(want); i++ {
		got := goTok{int(s.Offsets()[i]), s.Kinds()[i].Token(), literal(s, i)}
		if got != want[i] {
			c.diff = fmt.Sprintf("token %d: got %+v, want %+v", i, got, want[i])
		}
	}
	gotErrs := s.Errors()
	if c.diff == "" && len(gotErrs) != len(wantErrs) {
		c.diff = fmt.Sprintf("error count %d, want %d: got %v, want %v", len(gotErrs), len(wantErrs), gotErrs, wantErrs)
	}
	for i := 0; c.diff == "" && i < len(wantErrs); i++ {
		if gotErrs[i] != wantErrs[i] {
			c.diff = fmt.Sprintf("error %d: got %+v, want %+v", i, gotErrs[i], wantErrs[i])
		}
	}
	return c
}
