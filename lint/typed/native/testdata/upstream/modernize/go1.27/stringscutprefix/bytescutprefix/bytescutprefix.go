package bytescutprefix

import (
	"bytes"
)

func _() {
	if bytes.HasPrefix(bss, bspre) {  //@ diag(re"stringscutprefix: HasPrefix \\+ TrimPrefix can be simplified to CutPrefix")
		a := bytes.TrimPrefix(bss, bspre)
		_ = a
	}
	if bytes.HasPrefix([]byte(""), []byte("")) {  //@ diag(re"stringscutprefix: HasPrefix \\+ TrimPrefix can be simplified to CutPrefix")
		a := bytes.TrimPrefix([]byte(""), []byte(""))
		_ = a
	}

	if bytes.HasSuffix(bss, bssuf) {  //@ diag(re"stringscutprefix: HasSuffix \\+ TrimSuffix can be simplified to CutSuffix")
		a := bytes.TrimSuffix(bss, bssuf)
		_ = a
	}
	if bytes.HasSuffix([]byte(""), []byte("")) {  //@ diag(re"stringscutprefix: HasSuffix \\+ TrimSuffix can be simplified to CutSuffix")
		a := bytes.TrimSuffix([]byte(""), []byte(""))
		_ = a
	}
}
