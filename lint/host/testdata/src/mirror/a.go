package mirror

import "strings"

func A(b []byte) {
	_ = strings.Compare(string(b), string(b)) // want `avoid allocations with bytes\.Compare`
	_ = strings.Compare(string(b), "x")
}
