package shapes

import "net/http"

//line gen.go:40
func moved(h http.Header, k string) {
	_ = h.Get(http.CanonicalHeaderKey(k))
}
