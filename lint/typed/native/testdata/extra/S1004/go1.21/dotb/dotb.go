package dotb

import . "bytes"

func dotted(a, b []byte) bool {
	return Compare(a, b) == 0
}
