package scan

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
)

func indexNewlineLoop(b []byte) int {
	for i, c := range b {
		if c == '\n' {
			return i
		}
	}
	return -1
}

func indexNewlineSWAR(b []byte) int {
	const lo, hi, nl = 0x0101010101010101, 0x8080808080808080, 0x0A0A0A0A0A0A0A0A
	i := 0
	for ; i+8 <= len(b); i += 8 {
		w := binary.LittleEndian.Uint64(b[i:]) ^ nl
		if (w-lo)&^w&hi != 0 {
			break
		}
	}
	for ; i < len(b); i++ {
		if b[i] == '\n' {
			return i
		}
	}
	return -1
}

func stringEndIndexByte(b []byte) int {
	j := bytes.IndexByte(b, '"')
	if j < 0 || bytes.IndexByte(b[:j], '\\') >= 0 || bytes.IndexByte(b[:j], '\n') >= 0 || !clean(b[:j]) {
		return -1
	}
	return j + 1
}

var skipInputs = map[string][]byte{
	"short8":   []byte(strings.Repeat("x", 8) + "\n"),
	"short24":  []byte(strings.Repeat("x", 24) + "\n"),
	"medium80": []byte(strings.Repeat("x", 80) + "\n"),
	"long4096": []byte(strings.Repeat("x", 4096) + "\n"),
}

func BenchmarkSkipNewline(b *testing.B) {
	impls := map[string]func([]byte) int{"IndexByte": func(b []byte) int { return bytes.IndexByte(b, '\n') }, "Loop": indexNewlineLoop, "SWAR": indexNewlineSWAR}
	for _, in := range []string{"short8", "short24", "medium80", "long4096"} {
		for _, name := range []string{"IndexByte", "Loop", "SWAR"} {
			f, src := impls[name], skipInputs[in]
			b.Run(in+"/"+name, func(b *testing.B) {
				b.SetBytes(int64(len(src)))
				for b.Loop() {
					if f(src) < 0 {
						b.Fatal("no newline")
					}
				}
			})
		}
	}
}

func BenchmarkStringEnd(b *testing.B) {
	impls := map[string]func([]byte) int{"IndexByte": stringEndIndexByte, "Table": func(b []byte) int { return fastString(b, 0) }}
	for _, n := range []int{4, 16, 64, 1024} {
		src := []byte(strings.Repeat("a", n) + "\" tail")
		for _, name := range []string{"IndexByte", "Table"} {
			f := impls[name]
			b.Run(fmt.Sprintf("len%d/%s", n, name), func(b *testing.B) {
				b.SetBytes(int64(len(src)))
				for b.Loop() {
					if f(src) < 0 {
						b.Fatal("no end")
					}
				}
			})
		}
	}
}

var keywordWords = []string{"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type", "var"}

type keywordSlot struct {
	kind Kind
	word string
}

var keywordTable = func() (t [64]keywordSlot) {
	for _, w := range keywordWords {
		h := keywordHash([]byte(w))
		if t[h].word != "" {
			panic("imperfect hash")
		}
		t[h] = keywordSlot{keyword([]byte(w)), w}
	}
	return
}()

func keywordHash(b []byte) uint {
	return (uint(b[0])<<4 ^ uint(b[1]) + uint(len(b))) & 63
}

func keywordByHash(b []byte) Kind {
	if len(b) < 2 {
		return Ident
	}
	if slot := keywordTable[keywordHash(b)]; slot.word == string(b) {
		return slot.kind
	}
	return Ident
}

func BenchmarkKeyword(b *testing.B) {
	srcs, _ := benchSources(b)
	var s Scanner
	var words [][]byte
	for _, src := range srcs[:len(srcs)/8] {
		_ = s.Scan(src)
		for i, k := range s.Kinds() {
			if k == Ident || k.Token().IsKeyword() {
				words = append(words, s.Text(i))
			}
		}
	}
	for name, f := range map[string]func([]byte) Kind{"Switch": keyword, "Hash": keywordByHash} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				for _, w := range words {
					f(w)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(words)), "ns/word")
		})
	}
}
