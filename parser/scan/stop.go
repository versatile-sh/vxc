package scan

import (
	"encoding/binary"
	"math/bits"
)

func isStop(x, c1, c2, c3 byte) bool { return x == c1 || x == c2 || x == c3 || x == 0 || x >= 0x80 }

func indexStopLoop(b []byte, c1, c2, c3 byte) int {
	for i, x := range b {
		if isStop(x, c1, c2, c3) {
			return i
		}
	}
	return len(b)
}

func indexStopSWAR(b []byte, c1, c2, c3 byte) int {
	const lo, lo7, hi = 0x0101010101010101, 0x7f7f7f7f7f7f7f7f, 0x8080808080808080
	p1, p2, p3 := uint64(c1)*lo, uint64(c2)*lo, uint64(c3)*lo
	i := 0
	for ; i+8 <= len(b); i += 8 {
		w := binary.LittleEndian.Uint64(b[i:])
		x1, x2, x3 := w^p1, w^p2, w^p3
		z := ^((x1&lo7 + lo7) | x1) | ^((x2&lo7 + lo7) | x2) | ^((x3&lo7 + lo7) | x3) | ^(w&lo7 + lo7) | w
		if z &= hi; z != 0 {
			return i + bits.TrailingZeros64(z)>>3
		}
	}
	return i + indexStopLoop(b[i:], c1, c2, c3)
}
