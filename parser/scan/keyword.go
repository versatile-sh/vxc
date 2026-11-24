package scan

import "go/token"

type keywordSlot struct {
	word string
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
		t[h] = keywordSlot{w, Kind(k)}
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
