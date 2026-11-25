package dotb

import . "bytes"

func dotted(b, q []byte) []byte {
	if HasPrefix(b, q) {
		b = b[len(q):]
	}
	if HasSuffix(b, q) {
		b = TrimSuffix(b, q)
	}
	return b
}
