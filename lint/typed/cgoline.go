package typed

import (
	"bytes"
	"go/scanner"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
)

func cgoLines(dir, name string, src []byte, files []string) []byte {
	if len(files) == 0 || len(src) == 0 || filepath.Dir(name) == dir {
		return src
	}
	return remapCgoLines(src, dir, files)
}

func remapCgoLines(src []byte, dir string, files []string) []byte {
	if !bytes.Contains(src, []byte("line ")) {
		return src
	}
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, scanner.ScanComments)
	type edit struct {
		from, to int
		repl     []byte
	}
	var edits []edit
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT {
			continue
		}
		if strings.HasPrefix(lit, "//") && !atLineStart(src, file.Offset(pos)) {
			continue
		}
		repl, ok := rewriteLineComment(lit, dir, files)
		if !ok {
			continue
		}
		off := file.Offset(pos)
		edits = append(edits, edit{off, off + len(lit), []byte(repl)})
	}
	if len(edits) == 0 {
		return src
	}
	n := len(src)
	for _, e := range edits {
		n += len(e.repl) - (e.to - e.from)
	}
	out := make([]byte, 0, n)
	at := 0
	for _, e := range edits {
		out = append(out, src[at:e.from]...)
		out = append(out, e.repl...)
		at = e.to
	}
	return append(out, src[at:]...)
}

func atLineStart(src []byte, off int) bool {
	return off == 0 || src[off-1] == '\n'
}

func rewriteLineComment(lit, dir string, files []string) (string, bool) {
	block := strings.HasPrefix(lit, "/*")
	var body string
	switch {
	case strings.HasPrefix(lit, "//line "):
		body = lit[len("//line "):]
	case block && strings.HasPrefix(lit, "/*line ") && strings.HasSuffix(lit, "*/"):
		body = lit[len("/*line ") : len(lit)-2]
	default:
		return "", false
	}
	name, rest, ok := splitLineFile(body)
	if !ok || name == "" {
		return "", false
	}
	cleaned := filepath.Clean(name)
	base := filepath.Base(cleaned)
	if !slices.Contains(files, base) {
		return "", false
	}
	next := filepath.Join(dir, base)
	if cleaned == next {
		return "", false
	}
	if block {
		return "/*line " + next + rest + "*/", true
	}
	return "//line " + next + rest, true
}

func splitLineFile(body string) (name, rest string, ok bool) {
	i := strings.LastIndexByte(body, ':')
	if i <= 0 || !allDigits(body[i+1:]) {
		return "", "", false
	}
	name, rest = body[:i], body[i:]
	if j := strings.LastIndexByte(name, ':'); j >= 0 && allDigits(name[j+1:]) {
		rest = body[j:]
		name = body[:j]
	}
	return name, rest, true
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
