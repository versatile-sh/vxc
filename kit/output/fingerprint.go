package output

import (
	"bytes"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	hashBlock = 100
	hashMod   = 37
	hashEOF   = 65535
)

// LineHashes returns the primaryLocationLineHash of every line of src, as github/codeql-action computes it
// (src/fingerprints.ts): a rolling hash of the next 100 UTF-16 units without blanks, with a per-file count suffix.
func LineHashes(src []byte) []string {
	var out []string
	for _, h := range hashLines(src) {
		out = append(out, string(h.append(nil)))
	}
	return out
}

type lineHash struct {
	hash  uint64
	count int
}

func (h lineHash) append(b []byte) []byte {
	if h.count == 0 {
		return b
	}
	return strconv.AppendInt(append(strconv.AppendUint(b, h.hash, 16), ':'), int64(h.count), 10)
}

func hashLines(src []byte) []lineHash {
	h := newLineHasher(bytes.Count(src, []byte("\n")) + 1)
	var units []uint16
	for i := 0; i < len(src); {
		if c := src[i]; c < utf8.RuneSelf {
			h.char(uint64(c))
			i++
			continue
		}
		r, size := utf8.DecodeRune(src[i:])
		i += size
		units = utf16.AppendRune(units[:0], r)
		for _, u := range units {
			h.char(uint64(u))
		}
	}
	return h.finish()
}

func newLineHasher(lines int) *lineHasher {
	h := &lineHasher{firstMod: 1, counts: make(map[uint64]int, lines), out: make([]lineHash, 0, lines+1), lineStart: true}
	for range hashBlock {
		h.firstMod *= hashMod
	}
	for i := range h.lines {
		h.lines[i] = -1
	}
	return h
}

func (h *lineHasher) finish() []lineHash {
	h.char(hashEOF)
	for range hashBlock {
		if h.lines[h.index] != -1 {
			h.emit()
		}
		h.update(0)
	}
	return h.out
}

type lineHasher struct {
	window    [hashBlock]uint64
	lines     [hashBlock]int
	firstMod  uint64
	hash      uint64
	index     int
	line      int
	lineStart bool
	prevCR    bool
	counts    map[uint64]int
	out       []lineHash
}

func (h *lineHasher) char(c uint64) {
	if c == ' ' || c == '\t' || h.prevCR && c == '\n' {
		h.prevCR = false
		return
	}
	h.prevCR = c == '\r'
	if h.prevCR {
		c = '\n'
	}
	if h.lines[h.index] != -1 {
		h.emit()
	}
	if h.lineStart {
		h.lineStart = false
		h.line++
		h.lines[h.index] = h.line
	}
	if c == '\n' {
		h.lineStart = true
	}
	h.update(c)
}

func (h *lineHasher) update(c uint64) {
	begin := h.window[h.index]
	h.window[h.index] = c
	h.hash = hashMod*h.hash + c - h.firstMod*begin
	if h.index++; h.index == hashBlock {
		h.index = 0
	}
}

func (h *lineHasher) emit() {
	v := h.hash
	h.counts[v]++
	for len(h.out) < h.lines[h.index] {
		h.out = append(h.out, lineHash{})
	}
	h.out[h.lines[h.index]-1] = lineHash{v, h.counts[v]}
	h.lines[h.index] = -1
}
