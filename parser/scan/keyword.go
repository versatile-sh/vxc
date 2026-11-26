package scan

import (
	"encoding/binary"
	"go/token"
)

type keywordSlot struct {
	word string
	lo   uint64
	hi   uint64
	n    int
	kind Kind
}

var keywordTable = func() (t [64]keywordSlot) {
	for k := token.BREAK; k <= token.VAR; k++ {
		if !k.IsKeyword() {
			continue
		}
		w := k.String()
		h := keywordHash([]byte(w))
		if t[h].word != "" {
			panic("scan: keyword hash collision")
		}
		var b [8]byte
		copy(b[:], w)
		var hi uint64
		if len(w) > 8 {
			hi = binary.LittleEndian.Uint64([]byte(w[len(w)-8:]))
		}
		t[h] = keywordSlot{w, binary.LittleEndian.Uint64(b[:]), hi, len(w), Kind(k)}
	}
	return
}()

func keywordHash(b []byte) uint {
	return (uint(b[0])<<4 ^ uint(b[1]) + uint(len(b))) & 63
}

func keyword(b []byte) Kind {
	if len(b) < 2 {
		return Ident
	}
	if slot := &keywordTable[keywordHash(b)]; slot.word == string(b) {
		return slot.kind
	}
	return Ident
}
