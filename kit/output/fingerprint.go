package output

import (
	"strconv"
	"unicode/utf16"
)

const (
	hashBlock = 100
	hashMod   = 37
	hashEOF   = 65535
)

// LineHashes returns the primaryLocationLineHash of every line of src, as github/codeql-action computes it
// (src/fingerprints.ts): a rolling hash of the next 100 UTF-16 units without blanks, with a per-file count suffix.
func LineHashes(src []byte) []string {
	var h lineHasher
	h.firstMod = 1
	for range hashBlock {
		h.firstMod *= hashMod
	}
	for i := range h.lines {
		h.lines[i] = -1
	}
	h.counts = map[uint64]int{}
	h.lineStart = true
	for _, u := range utf16.Encode([]rune(string(src))) {
		h.char(uint64(u))
	}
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
	out       []string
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
	h.index = (h.index + 1) % hashBlock
}

func (h *lineHasher) emit() {
	v := h.hash
	h.counts[v]++
	for len(h.out) < h.lines[h.index] {
		h.out = append(h.out, "")
	}
	h.out[h.lines[h.index]-1] = strconv.FormatUint(v, 16) + ":" + strconv.Itoa(h.counts[v])
	h.lines[h.index] = -1
}
