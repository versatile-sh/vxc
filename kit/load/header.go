package load

import (
	"bytes"
	"go/ast"
	"go/token"
	"io"

	"github.com/versatile-sh/vxc/parser/scan"
)

const (
	headerChunk  = 1024
	headerMax    = 1 << 18
	embedFileMax = 1 << 24
	keepBuf      = 1 << 16
	maxIntern    = 8192
	needMore     = scan.Kind(254)
	safeMargin   = 3
	embedPrefix  = "//go:embed"
)

var bom = []byte{0xef, 0xbb, 0xbf}

var importByte = importBytes()

func importBytes() (t [256]bool) {
	const illegal = "!\"#$%&'()*,:;<=>?[\\]^{|}`"
	for b := 0x21; b < 0x7f; b++ {
		t[b] = !bytes.ContainsRune([]byte(illegal), rune(b))
	}
	return t
}

type span struct{ start, end int }

type scratch struct {
	buf    []byte
	src    []byte
	sc     scan.Scanner
	exprs  map[string]int8
	intern map[string]string
	pkg    span
	spans  []span
	embeds []string
	imps   [3][]string
	embs   [3][]string
	embed  bool
	cgo    bool
}

func newScratch() *scratch {
	return &scratch{buf: make([]byte, 0, headerChunk), exprs: map[string]int8{}, intern: map[string]string{}}
}

func (m *matcher) get() *scratch { return m.pool.Get().(*scratch) }

func (m *matcher) put(s *scratch) {
	if cap(s.buf) > keepBuf {
		s.buf = make([]byte, 0, headerChunk)
		s.sc = scan.Scanner{}
	}
	s.src = nil
	m.pool.Put(s)
}

func (s *scratch) strip() bool {
	s.src = s.buf
	s.src = bytes.TrimPrefix(s.src, bom)
	return !bytes.HasPrefix(s.src, bom)
}

func (s *scratch) str(b []byte) string {
	if v, ok := s.intern[string(b)]; ok {
		return v
	}
	if len(s.intern) >= maxIntern {
		clear(s.intern)
	}
	v := string(b)
	s.intern[v] = v
	return v
}

func (s *scratch) read(r io.Reader, target int) (eof bool, err error) {
	if cap(s.buf) < target {
		grown := make([]byte, len(s.buf), target)
		copy(grown, s.buf)
		s.buf = grown
	}
	for {
		n, err := r.Read(s.buf[len(s.buf):target])
		s.buf = s.buf[:len(s.buf)+n]
		if err == io.EOF {
			return true, nil
		}
		if err != nil || n > 0 {
			return false, err
		}
	}
}

func (m *matcher) file(s *scratch, path string) (match, ok bool) {
	r, err := m.open(path)
	if err != nil {
		return false, false
	}
	defer r.Close()
	s.buf = s.buf[:0]
	complete := false
	for {
		target := max(headerChunk, 2*len(s.buf))
		if target > headerMax {
			return false, false
		}
		eof, err := s.read(r, target)
		if err != nil {
			return false, false
		}
		complete = complete || eof
		if !s.strip() {
			return false, false
		}
		st, end := s.header(complete)
		if st == headerMore && !complete {
			continue
		}
		if st != headerOK {
			return false, false
		}
		match, ok = m.shouldBuild(s, s.src[:end])
		if !ok || !match {
			return false, ok
		}
		return true, m.embedPatterns(s, r, complete)
	}
}

func (m *matcher) embedPatterns(s *scratch, r io.Reader, complete bool) bool {
	s.embeds = s.embeds[:0]
	if !s.embed {
		return true
	}
	for !complete {
		if len(s.buf) >= embedFileMax {
			return false
		}
		eof, err := s.read(r, 2*len(s.buf))
		if err != nil {
			return false
		}
		complete = eof
	}
	if !s.strip() || s.sc.Scan(s.src) != nil {
		return false
	}
	for _, ci := range s.sc.Comments() {
		text := s.sc.Text(int(ci))
		if !bytes.HasPrefix(text, []byte(embedPrefix)) {
			continue
		}
		if bytes.IndexByte(text, '\r') >= 0 {
			return false
		}
		dir, ok := ast.ParseDirective(token.Pos(1), string(text))
		if !ok || dir.Tool != "go" || dir.Name != "embed" {
			continue
		}
		args, err := dir.ParseArgs()
		if err != nil {
			continue
		}
		for _, a := range args {
			s.embeds = append(s.embeds, a.Arg)
		}
	}
	return true
}

type headerStatus uint8

const (
	headerMore headerStatus = iota
	headerDecline
	headerOK
)

func (s *scratch) header(complete bool) (headerStatus, int) {
	src := s.src
	if s.sc.Scan(src) != nil {
		return headerDecline, 0
	}
	kinds, offs, ends := s.sc.Kinds(), s.sc.Offsets(), s.sc.Ends()
	limit := len(kinds)
	if !complete {
		for limit > 0 && int(ends[limit-1])+safeMargin > len(src) {
			limit--
		}
	}
	i := 0
	peek := func() scan.Kind {
		for i < limit && kinds[i] == scan.Comment {
			i++
		}
		if i >= limit {
			return needMore
		}
		return kinds[i]
	}
	fail := func(k scan.Kind) (headerStatus, int) {
		if k == needMore {
			return headerMore, 0
		}
		return headerDecline, 0
	}
	semi := func() (headerStatus, bool) {
		switch k := peek(); k {
		case scan.Semicolon, scan.AutoSemi:
			i++
			return headerOK, true
		default:
			st, _ := fail(k)
			return st, false
		}
	}
	s.spans, s.embed, s.cgo = s.spans[:0], false, false
	if k := peek(); k != scan.Package {
		return fail(k)
	}
	i++
	if k := peek(); k != scan.Ident {
		return fail(k)
	}
	s.pkg = span{int(offs[i]), int(ends[i])}
	i++
	if st, ok := semi(); !ok {
		return st, 0
	}
	spec := func() (headerStatus, bool) {
		k := peek()
		if k == scan.Ident || k == scan.Period {
			i++
			k = peek()
		}
		if k != scan.String {
			st, _ := fail(k)
			return st, false
		}
		sp := span{int(offs[i]), int(ends[i])}
		i++
		if !s.importPath(sp) {
			return headerDecline, false
		}
		return headerOK, true
	}
	for {
		k := peek()
		if k == needMore {
			return headerMore, 0
		}
		if k != scan.Import {
			if k != scan.EOF && (k == scan.Semicolon || k == scan.AutoSemi || src[offs[i]] == 'i' || src[offs[i]] == '/') {
				return headerDecline, 0
			}
			break
		}
		i++
		if peek() == scan.Lparen {
			i++
			for {
				k := peek()
				if k == scan.Rparen {
					i++
					break
				}
				if st, ok := spec(); !ok {
					return st, 0
				}
				switch k := peek(); k {
				case scan.Semicolon, scan.AutoSemi:
					i++
				case scan.Rparen:
				default:
					return fail(k)
				}
			}
		} else if st, ok := spec(); !ok {
			return st, 0
		}
		if st, ok := semi(); !ok {
			return st, 0
		}
	}
	for _, e := range s.sc.Errors() {
		if e.Offset <= int(offs[i]) {
			return headerDecline, 0
		}
	}
	return headerOK, int(offs[i])
}

func (s *scratch) importPath(sp span) bool {
	lit := s.src[sp.start:sp.end]
	if len(lit) < 3 || lit[0] != lit[len(lit)-1] {
		return false
	}
	body := lit[1 : len(lit)-1]
	for _, b := range body {
		if !importByte[b] {
			return false
		}
	}
	switch string(body) {
	case "embed":
		s.embed = true
	case "C":
		s.cgo = true
	}
	s.spans = append(s.spans, span{sp.start + 1, sp.end - 1})
	return true
}
