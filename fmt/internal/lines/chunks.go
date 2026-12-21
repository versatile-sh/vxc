package lines

import (
	"bytes"

	"github.com/versatile-sh/vxc/fmt/internal/golines/shorten"
	"github.com/versatile-sh/vxc/parser/scan"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const chunkSep = "\n\n"

func processChunks(s *shorten.Shortener, src []byte, cfg Config) (out []byte, ok bool) {
	if cfg.ShortenComment || bytes.Contains(src, []byte("//golines:")) || bytes.IndexByte(src, '\r') >= 0 {
		return nil, false
	}
	chunks, header, ok := split(src)
	if !ok || len(chunks) < 2 {
		return nil, false
	}
	var active []int
	var small []byte
	for i, c := range chunks {
		if i > header && blockComment(c) {
			return nil, false
		}
		if i > header && !s.Long(c) && !maybeTagged(c) {
			continue
		}
		if len(active) > 0 {
			small = append(small, chunkSep...)
		}
		small = append(small, c...)
		active = append(active, i)
	}
	if len(active) == len(chunks) {
		return nil, false
	}
	small = append(small, '\n')
	res, err := s.Process(small)
	if err != nil {
		return nil, false
	}
	parts, _, ok := split(res)
	if !ok || len(parts) != len(active) {
		return nil, false
	}
	for k, i := range active {
		chunks[i] = parts[k]
	}
	return append(bytes.Join(chunks, []byte(chunkSep)), '\n'), true
}

func blockComment(chunk []byte) bool {
	for {
		_, rest, ok := bytes.Cut(chunk, []byte("/*"))
		if !ok {
			return false
		}
		text, after, closed := bytes.Cut(rest, []byte("*/"))
		if !closed || bytes.IndexByte(text, '\n') >= 0 {
			return true
		}
		chunk = after
	}
}

func maybeTagged(chunk []byte) bool {
	return bytes.Contains(chunk, []byte("struct")) && bytes.ContainsAny(chunk, "`\"")
}

func split(src []byte) (chunks [][]byte, header int, ok bool) {
	if len(src) == 0 || src[len(src)-1] != '\n' {
		return nil, 0, false
	}
	var p syntax.Parser
	f, err := p.Parse(src)
	if err != nil || f == nil || f.Aborted {
		return nil, 0, false
	}
	depth, start, last := 0, 0, 0
	ended := true
	for t, k := range f.TokKind {
		switch k {
		case scan.EOF:
			continue
		case scan.Semicolon, scan.AutoSemi:
			ended = true
			continue
		}
		off := int(f.TokOff[t])
		if gap := src[last:off]; depth == 0 && ended && last > 0 && bytes.Equal(gap, []byte(chunkSep)) {
			chunks = append(chunks, src[start:last])
			start = off
		}
		last = int(f.TokEnd[t])
		if k == scan.Comment {
			continue
		}
		ended = false
		switch k {
		case scan.Package:
			header = len(chunks)
		case scan.Lparen, scan.Lbrace, scan.Lbrack:
			depth++
		case scan.Rparen, scan.Rbrace, scan.Rbrack:
			depth--
		}
	}
	if depth != 0 || last != len(src)-1 {
		return nil, 0, false
	}
	return append(chunks, src[start:last]), header, true
}
