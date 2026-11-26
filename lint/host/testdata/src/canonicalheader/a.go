package canonicalheader

import "net/http"

func F(h http.Header) {
	h.Set("x-trace-id", "1") // want `use "X-Trace-Id" instead of "x-trace-id"`
	h.Set("X-Request-ID", "1")
	h.Set("x-api-key", "1") // want `use "X-Api-Key" instead of "x-api-key"`
	h.Set("Content-Type", "a")
}
