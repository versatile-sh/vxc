package dotted

import . "bytes"

func dotted(b []byte) {
	_ = SplitN(b, b, -1)
}
