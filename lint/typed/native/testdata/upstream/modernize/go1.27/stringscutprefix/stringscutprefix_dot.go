package stringscutprefix

import (
	. "strings"
)

// test supported cases of pattern 1 - CutPrefix
func _() {
	if HasPrefix(s, pre) {  //@ diag(re"stringscutprefix: HasPrefix \\+ TrimPrefix can be simplified to CutPrefix")
		a := TrimPrefix(s, pre)
		_ = a
	}
}

// test supported cases of pattern 1 - CutSuffix
func _() {
	if HasSuffix(s, suf) {  //@ diag(re"stringscutprefix: HasSuffix \\+ TrimSuffix can be simplified to CutSuffix")
		a := TrimSuffix(s, suf)
		_ = a
	}
}

// test supported cases of pattern2 - CutPrefix
func _() {
	if after := TrimPrefix(s, pre); after != s {  //@ diag(re"stringscutprefix: TrimPrefix can be simplified to CutPrefix")
		println(after)
	}
	if after := TrimPrefix(s, pre); s != after {  //@ diag(re"stringscutprefix: TrimPrefix can be simplified to CutPrefix")
		println(after)
	}
}

// test supported cases of pattern2 - CutSuffix
func _() {
	if before := TrimSuffix(s, suf); before != s {  //@ diag(re"stringscutprefix: TrimSuffix can be simplified to CutSuffix")
		println(before)
	}
	if before := TrimSuffix(s, suf); s != before {  //@ diag(re"stringscutprefix: TrimSuffix can be simplified to CutSuffix")
		println(before)
	}
}
