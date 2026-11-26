package canonicalheadernodefault

import "net/http"

func F(h http.Header) {
	h.Set("X-Request-ID", "1") // want `use "X-Request-Id" instead of "X-Request-ID"`
	h.Set("x-api-key", "1")    // want `use "X-Api-Key" instead of "x-api-key"`
}
