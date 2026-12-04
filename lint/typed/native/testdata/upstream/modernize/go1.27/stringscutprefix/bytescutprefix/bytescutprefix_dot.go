package bytescutprefix

import (
	. "bytes"
)

var bss, bspre, bssuf []byte

// test supported cases of pattern 1
func _() {
	if HasPrefix(bss, bspre) {  //@ diag(re"stringscutprefix: HasPrefix \\+ TrimPrefix can be simplified to CutPrefix")
		a := TrimPrefix(bss, bspre)
		_ = a
	}

	if HasSuffix(bss, bssuf) {  //@ diag(re"stringscutprefix: HasSuffix \\+ TrimSuffix can be simplified to CutSuffix")
		b := TrimSuffix(bss, bssuf)
		_ = b
	}
}
