package canonicalheaderexclusions

import "net/http"

func F(h http.Header) {
	h.Set("x-api-key", "1")
	h.Set("x-sub", "1")
	h.Set("x-extra", "1")
	h.Set("x-trace-id", "1") // want `use "X-Trace-Id" instead of "x-trace-id"`
}
