package shapes

import . "net/http"

func dotted(h Header, k string) {
	_ = h.Get(CanonicalHeaderKey(k))
}
