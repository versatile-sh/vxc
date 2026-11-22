//go:build !purego

package scan

import "math/bits"

func appendNewlines(dst []uint32, src []byte) []uint32 {
	var masks [64]uint64
	base := 0
	for {
		k := min((len(src)-base)/64, len(masks))
		eqMasksSSE2(src[base:base+k*64], '\n', masks[:k])
		for i, m := range masks[:k] {
			at := base + i*64 + 1
			for m != 0 {
				dst = append(dst, uint32(at+bits.TrailingZeros64(m)))
				m &= m - 1
			}
		}
		base += k * 64
		if k < len(masks) {
			return appendNewlinesFrom(dst, src, base)
		}
	}
}

func indexStop(b []byte, c1, c2, c3 byte) int {
	i := indexStopSSE2(b, c1, c2, c3)
	return i + indexStopLoop(b[i:], c1, c2, c3)
}

//go:noescape
func eqMasksSSE2(src []byte, c byte, dst []uint64)

//go:noescape
func indexStopSSE2(b []byte, c1, c2, c3 byte) int
