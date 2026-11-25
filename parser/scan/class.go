package scan

import "math/bits"

const (
	swarLo  = 0x0101010101010101
	swarLo7 = 0x7f7f7f7f7f7f7f7f
	swarHi  = 0x8080808080808080
)

func eqBytes(x uint64, c byte) uint64 {
	y := x ^ uint64(c)*swarLo
	return ^((y&swarLo7 + swarLo7) | y) & swarHi
}

func idRun(w uint64) int { return bits.TrailingZeros64(notID(w)) >> 3 }

func notID(w uint64) uint64 {
	x := w & swarLo7
	l := x | 0x20*swarLo
	id := (l+(0x80-'a')*swarLo)&^(l+(0x80-'z'-1)*swarLo) | (x+(0x80-'0')*swarLo)&^(x+(0x80-'9'-1)*swarLo) | eqBytes(x, '_')
	return (^id | w) & swarHi
}

func wsRun(w uint64, semi bool) int {
	ws := eqBytes(w, ' ') | eqBytes(w, '\t') | eqBytes(w, '\r')
	if !semi {
		ws |= eqBytes(w, '\n')
	}
	return bits.TrailingZeros64(^ws&swarHi) >> 3
}
