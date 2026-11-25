package shapes

import (
	"bytes"
	by "bytes"

	"example.com/fakebytes"
)

var cmp = bytes.Compare

func compares(a, b []byte, s string) {
	_ = bytes.Compare(a, b) == 0
	_ = bytes.Compare(a, b) != 0
	_ = (bytes.Compare(a, b)) == (0)
	_ = (bytes.Compare)(a, b) == 0
	_ = bytes.Compare((a), b) == 0
	_ = by.Compare(a, b) == 0
	_ = bytes.Compare(a[1:], []byte(s)) == 0x0
	_ = bytes.Compare(a, b) == -0
	_ = bytes.Compare(a, b) < 0
	_ = bytes.Compare(a, b) == 1
	_ = 0 == bytes.Compare(a, b)
	_ = cmp(a, b) == 0
	_ = fakebytes.Compare(a, b) == 0
	_ = bytes.Compare(
		a,
		b,
	) == 0
	if bytes.Compare(a, b) != 0 {
		return
	}
}
