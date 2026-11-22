package scan

import "bytes"

// Lines appends to dst[:0] the offset 0 and the offset after each newline that is not the last byte, the line table
// go/token keeps for src; like Scan, it requires src under 4 GiB.
func Lines(dst []uint32, src []byte) []uint32 {
	dst = appendNewlines(append(dst[:0], 0), src)
	if len(dst) > 1 && dst[len(dst)-1] == uint32(len(src)) {
		dst = dst[:len(dst)-1]
	}
	return dst
}

func appendNewlinesFrom(dst []uint32, src []byte, off int) []uint32 {
	for {
		i := bytes.IndexByte(src[off:], '\n')
		if i < 0 {
			return dst
		}
		off += i + 1
		dst = append(dst, uint32(off))
	}
}
